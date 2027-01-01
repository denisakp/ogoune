package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/denisakp/ogoune/internal/domain"
)

// SlackNotifier posts to a Slack incoming webhook.
//
// The payload is the minimal documented shape ({"text": ...}, mrkdwn). Channel
// and username are only sent when set: Slack's current app-based incoming
// webhooks ignore them (they inherit the app configuration), legacy webhooks
// honor them.
type SlackNotifier struct {
	client   *http.Client
	url      string
	channel  string
	username string
}

// NewSlackNotifier creates a SlackNotifier.
func NewSlackNotifier(url, channel, username string) *SlackNotifier {
	return &SlackNotifier{
		url:      url,
		channel:  channel,
		username: username,
		client:   &http.Client{Timeout: 10 * time.Second},
	}
}

// Send posts a message describing the payload.
func (n *SlackNotifier) Send(ctx context.Context, payload NotificationPayload) error {
	if n.url == "" {
		return fmt.Errorf("slack webhook url is empty")
	}

	text, err := slackText(payload)
	if err != nil {
		return err
	}

	body := map[string]string{"text": text}
	if n.channel != "" {
		body["channel"] = n.channel
	}
	if n.username != "" {
		body["username"] = n.username
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal slack payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.url, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("failed to create slack request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send slack notification: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// Slack explains a refusal in a short plain-text body (invalid_payload,
		// no_service, ...). Keep the first bytes; never the URL, which is a secret.
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
		return fmt.Errorf("slack returned non-success status %d: %s", resp.StatusCode, strings.TrimSpace(string(detail)))
	}
	return nil
}

// slackEscape neutralizes the three characters Slack treats as control
// characters in mrkdwn, so a monitor name cannot inject a link or a mention.
func slackEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

func slackName(r domain.Resource, fallbackID string) string {
	if r.Name != "" {
		return slackEscape(r.Name)
	}
	return "monitor " + slackEscape(fallbackID)
}

// slackText renders one payload as mrkdwn. A payload kind it cannot render is
// an error, like the webhook notifier, rather than an empty message.
func slackText(p NotificationPayload) (string, error) {
	switch {
	case p.Incident != nil:
		inc := p.Incident
		name := slackName(inc.Resource, inc.ResourceID)
		if inc.ResolvedAt != nil {
			text := fmt.Sprintf(":large_green_circle: *%s* is back UP", name)
			if d := inc.ResolvedAt.Sub(inc.StartedAt); d > 0 {
				text += fmt.Sprintf("\nDown for %s", d.Round(time.Second))
			}
			return text, nil
		}
		text := fmt.Sprintf(":red_circle: *%s* is DOWN", name)
		if e := p.Escalation; e != nil {
			text = fmt.Sprintf("Escalation %d/%d (%s), down for %d min\n",
				e.Step, e.TotalSteps, slackEscape(oneLine(e.PolicyName)), e.OpenMinutes) + text
		}
		if inc.Cause != "" {
			text += "\nCause: " + slackEscape(inc.Cause)
		}
		if inc.Resource.Target != "" {
			text += "\nTarget: " + slackEscape(inc.Resource.Target)
		}
		return text, nil
	case p.Reminder != nil:
		rem := p.Reminder
		return fmt.Sprintf(":bell: *%s* is still DOWN (%d min)\nTarget: %s",
			slackEscape(rem.Resource.Name), rem.ElapsedMinutes, slackEscape(rem.Resource.Target)), nil
	case p.Flapping != nil:
		f := p.Flapping
		if f.Stabilized {
			return fmt.Sprintf(":white_check_mark: *%s* stopped flapping (now %s)",
				slackEscape(f.Resource.Name), slackEscape(string(f.FinalStatus))), nil
		}
		return fmt.Sprintf(":warning: *%s* is flapping: %d state changes in %ds",
			slackEscape(f.Resource.Name), f.TransitionCount, f.WindowSeconds), nil
	case p.Expiry != nil:
		e := p.Expiry
		return fmt.Sprintf(":hourglass_flowing_sand: *%s* %s expires in %d day(s) (%s)",
			slackEscape(e.Resource.Name), slackEscape(e.ExpiryType), e.DaysRemaining, e.ExpiresAt.Format("2006-01-02")), nil
	case p.Component != nil:
		c := p.Component
		text := fmt.Sprintf(":information_source: Component *%s* is now %s",
			slackEscape(c.Component.Name), slackEscape(string(c.Status)))
		if len(c.Impacted) > 0 {
			names := make([]string, 0, len(c.Impacted))
			for _, r := range c.Impacted {
				names = append(names, slackEscape(r.Name))
			}
			text += "\nImpacted: " + strings.Join(names, ", ")
		}
		return text, nil
	case p.Operator != nil:
		op := p.Operator
		text := "*" + slackEscape(op.Title) + "*"
		if op.Body != "" {
			text += "\n" + slackEscape(op.Body)
		}
		for _, item := range op.Items {
			text += "\n• " + slackEscape(item)
		}
		return text, nil
	default:
		return "", fmt.Errorf("slack notifier cannot render this notification payload")
	}
}
