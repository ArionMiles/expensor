---
title: Adding bank support
description: Request support for a bank's transaction emails or contribute an extraction rule and sample emails.
---

## Request support

Open a [Bank Support issue](https://github.com/ArionMiles/expensor/issues/new?template=bank_support.yml) and include a redacted sample email. This gives contributors an example of what Expensor needs to recognize and extract.

## Contribute an extraction rule

Start with the Bank Support issue and sample email above. The Rule editor lets you test a rule against sample emails and export the files needed for a contribution.

1. In Expensor, open **Rules → New Rule**. If the email appears in Diagnostics, use its fix action to open the Rule editor with the sample preloaded.
2. Fill in the rule details, including the exact sender addresses, subject text, source type, bank, and extraction fields.
3. Add at least one redacted sample email to the workbench and fill in the expected amount, merchant, and currency.
4. Click **Save Rule** and choose **Export & Continue** when the contribution prompt appears.
5. Fork the repository, create a branch, add the exported files as described below, and submit a pull request.

## Add the exported files

The export downloads a zip with the rule and one fixture for each populated workbench sample.

- Copy the rule entry from `<rule-name>.rule.json` into the `rules` array in `backend/internal/catalog/content/rules.json`. This file is the source of truth for bundled rules. If the export includes a new source type or bank, add the value to `presets.source_types` or `presets.banks` in the same file.
- Copy each `<bank>_<source-type>_<case>.rule.fixture` file into `tests/data/rule-emails/`.

Use lowercase filename segments, such as `hdfc_credit-card_classic-spend.rule.fixture`. Each fixture contains one redacted email with YAML front matter above the raw email. Keep the email realistic enough for the rule to match. The test runner reads the named rule from `rules.json` and checks sender and subject matching, amount, merchant, and currency. Keep regexes in `rules.json`.

This example shows the fixture front matter and the email below the closing `---`.

```yaml
---
rule: HDFC Credit Card
sender: alerts@hdfcbank.net
subject: "Alert : Update on your HDFC Bank Credit Card"
expected:
  amount: 999.00
  merchant: SWIGGY
  currency: INR
---
Dear Customer,
Rs.999.00 spent at SWIGGY on your HDFC Credit Card on 12-Apr-2026.
```
