# Announcements

An **announcement** is a banner shown at the top of the Ogoune interface to everyone who is signed in: a planned migration, a known problem, a change of on-call contact. It is **not** shown on the public status page.

## Publish one

Open **Settings → Announcements** and fill in:

| Field | |
|---|---|
| Severity | `info`, `warning`, `success` or `error`. It sets the colour and the icon. |
| Title | Required. |
| Description | Optional second line. |
| Dismissible | Lets each person close the banner. The choice is kept in their browser, so the banner comes back on another device. |

The banner appears when a page of the interface is loaded, so people already signed in see it after a refresh. One banner is shown at a time, the most recent first; closing it reveals the next one.

An announcement has no end date. Remove it from the **Active** list when it no longer applies.

## Over the API

```bash
curl -X POST https://your-ogoune/api/v1/announcements \
  -H "Authorization: Bearer $OGOUNE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"severity": "warning", "title": "Database migration tonight", "description": "From 22:00 to 23:00 UTC", "dismissible": true}'
```

`GET /api/v1/announcements` lists the active ones and `DELETE /api/v1/announcements/{id}` removes one. Publishing and removing need a read-write key.
