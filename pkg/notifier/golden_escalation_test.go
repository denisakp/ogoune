package notifier

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func goldenEscalation() *EscalationNotification {
	return &EscalationNotification{PolicyName: "Payments", Step: 2, TotalSteps: 3, OpenMinutes: 15}
}

func slackPayloadText(t *testing.T, payload NotificationPayload) string {
	t.Helper()
	srv, got := slackServer(t, 200, "ok")
	require.NoError(t, NewSlackNotifier(srv.URL, "", "").Send(context.Background(), payload))
	return (*got)["text"]
}

func pagerDutyRaw(t *testing.T, payload NotificationPayload) []byte {
	t.Helper()
	f := newFakePagerDuty(t, 202)
	var sleeps []time.Duration
	require.NoError(t, f.notifier(&sleeps).Send(context.Background(), payload))
	require.Len(t, f.raw, 1)
	return f.raw[0]
}

func TestGoldenEscalation(t *testing.T) {
	payload := NotificationPayload{Incident: goldenIncident(), Escalation: goldenEscalation()}

	subject, body := (&SMTPNotifier{}).escalatedEmailContent(*payload.Incident, nil, payload.Escalation)
	assertGolden(t, "escalation_email_subject.golden", []byte(subject))
	assertGolden(t, "escalation_email_body.golden.html", []byte(body))
	assertGolden(t, "escalation_webhook.golden.json", captureWebhook(t, payload))
	assertGolden(t, "escalation_slack.golden.txt", []byte(slackPayloadText(t, payload)))
	assertGolden(t, "escalation_pagerduty.golden.json", pagerDutyRaw(t, payload))
}

func TestEscalation_PagerDutyKeyAndActionAreUnchanged(t *testing.T) {
	var usual, escalated pdEvent
	require.NoError(t, json.Unmarshal(pagerDutyRaw(t, NotificationPayload{Incident: goldenIncident()}), &usual))
	require.NoError(t, json.Unmarshal(pagerDutyRaw(t, NotificationPayload{Incident: goldenIncident(), Escalation: goldenEscalation()}), &escalated))

	assert.Equal(t, usual.DedupKey, escalated.DedupKey)
	assert.Equal(t, usual.EventAction, escalated.EventAction)
	assert.NotContains(t, usual.Payload.CustomDetails, "escalation")
	assert.Contains(t, escalated.Payload.CustomDetails, "escalation")
}

func TestEscalation_PolicyNameIsEscaped(t *testing.T) {
	esc := goldenEscalation()
	esc.PolicyName = "<!channel> & co\r\nBcc: x@example.com"
	payload := NotificationPayload{Incident: goldenIncident(), Escalation: esc}

	subject, body := (&SMTPNotifier{}).escalatedEmailContent(*payload.Incident, nil, esc)
	assert.NotContains(t, subject, "Bcc")
	assert.NotContains(t, body, "<!channel>")
	assert.Contains(t, body, "&lt;!channel&gt; &amp; co  Bcc")

	text := slackPayloadText(t, payload)
	assert.Contains(t, text, "Escalation 2/3 (&lt;!channel&gt; &amp; co  Bcc: x@example.com), down for 15 min\n")
}

func TestEscalation_ResolvedIncidentIsUnchanged(t *testing.T) {
	inc := goldenIncident()
	resolved := inc.StartedAt.Add(time.Minute)
	inc.ResolvedAt = &resolved
	usual := NotificationPayload{Incident: inc}
	escalated := NotificationPayload{Incident: inc, Escalation: goldenEscalation()}

	n := &SMTPNotifier{}
	wantSubject, wantBody := n.incidentEmailContent(*inc, nil)
	subject, body := n.escalatedEmailContent(*inc, nil, escalated.Escalation)
	assert.Equal(t, wantSubject, subject)
	assert.Equal(t, wantBody, body)
	assert.Equal(t, captureWebhook(t, usual), captureWebhook(t, escalated))
	assert.Equal(t, slackPayloadText(t, usual), slackPayloadText(t, escalated))
	assert.Equal(t, pagerDutyRaw(t, usual), pagerDutyRaw(t, escalated))
}
