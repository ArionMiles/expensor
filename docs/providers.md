---
title: Email providers
description: Connect Gmail or give a Docker installation read access to your Thunderbird profile.
---

Connect your email source during Expensor's onboarding wizard. You can also configure readers from the web UI after onboarding.

## Gmail

Choose Gmail in Expensor and follow the provider's setup guide in the web UI. It walks you through enabling the Gmail API, uploading OAuth credentials, and authorizing the account Expensor should read.

## Thunderbird

For a native installation, choose Thunderbird in Expensor and select the profile and mailboxes you want to scan.

If Expensor runs in Docker, mount your Thunderbird profile directory read-only. Add these entries to the existing `expensor` service alongside its data volume and environment settings. Set `THUNDERBIRD_DATA_DIR` to the mounted path so Expensor can discover the profile.

```yaml
services:
  expensor:
    environment:
      THUNDERBIRD_DATA_DIR: /thunderbird-profile
    volumes:
      - /path/to/Thunderbird/Profiles/your.profile:/thunderbird-profile:ro
```

Apply the Compose changes with `docker compose up -d`, using the same Compose file options as your installation. Then select the mounted profile and mailboxes in Expensor.
