---
title: String extraction rules
description: Choose which UI strings to add to Expensor's message catalog.
---

See [Contribute translations](/i18n/adding-translations) to add a locale or translate catalog entries.

- Shared navigation, command, settings tab, and repeated control labels use `MessageKey`.
- Page-specific one-off copy may remain inline until the page is touched for feature work.
- Dates, times, currency, and counts use helpers from `frontend/src/i18n/format.ts`.
- Do not concatenate translated fragments around dynamic values. Add a complete message helper instead.

Run this command to find hard-coded locale formatting.

```bash
rg -n "toLocaleString\\('en|toLocaleDateString\\('en|Intl\\." frontend/src
```
