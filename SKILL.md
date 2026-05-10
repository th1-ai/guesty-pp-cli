---
name: pp-guesty
description: "Printing Press CLI for Guesty. Discovered API spec for guesty (crowd-sniff)"
author: "DigiGrowthAgency"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - guesty-pp-cli
---

# Guesty — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `guesty-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install guesty --cli-only
   ```
2. Verify: `guesty-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

Discovered API spec for guesty (crowd-sniff)

## HTTP Transport

This CLI uses Chrome-compatible HTTP transport for browser-facing endpoints. It does not require a resident browser process for normal API calls.

## Command Reference

**additional-fees** — Operations on account

- `guesty-pp-cli additional-fees create_account` — POST /v1/additional-fees/account
- `guesty-pp-cli additional-fees create_amount` — POST /v1/additional-fees/quotes/{id}/amount
- `guesty-pp-cli additional-fees create_listing` — POST /v1/additional-fees/listing/{id}
- `guesty-pp-cli additional-fees create_upsells` — POST /v1/additional-fees/inquiries/{id}/upsells
- `guesty-pp-cli additional-fees delete_additional_fees` — DELETE /v1/additional-fees/{id}
- `guesty-pp-cli additional-fees update_additional_fees` — PATCH /v1/additional-fees/{id}

**address** — Operations on geocode

- `guesty-pp-cli address create_geocode` — POST /v1/address/geocode
- `guesty-pp-cli address update_complex` — PUT /v1/address/{id}/update/complex
- `guesty-pp-cli address update_update` — PUT /v1/address/{id}/update

**availability-pricing** — Operations on listings

- `guesty-pp-cli availability-pricing <id>` — PUT /v1/availability-pricing/api/calendar/listings/{id}

**channel-commission** — Operations on account

- `guesty-pp-cli channel-commission update_account` — PUT /v1/channel-commission/account
- `guesty-pp-cli channel-commission update_listings` — PUT /v1/channel-commission/listings

**contacts** — Operations on contacts

- `guesty-pp-cli contacts create_contacts` — POST /v1/contacts
- `guesty-pp-cli contacts delete_contacts` — DELETE /v1/contacts/{id}
- `guesty-pp-cli contacts update_contacts` — PUT /v1/contacts/{id}

**expenses-api** — Operations on expenses

- `guesty-pp-cli expenses-api create_attachments` — POST /v1/expenses-api/expenses/{id}/attachments
- `guesty-pp-cli expenses-api create_expenses` — POST /v1/expenses-api/expenses
- `guesty-pp-cli expenses-api delete_attachments` — DELETE /v1/expenses-api/expenses/{id}/attachments/{id}

**guests** — Operations on payment-methods

- `guesty-pp-cli guests <id>` — POST /v1/guests/{id}/payment-methods

**icalendar-api** — Operations on exported-calendars

- `guesty-pp-cli icalendar-api create_exported_calendars` — POST /v1/icalendar-api/exported-calendars
- `guesty-pp-cli icalendar-api create_imported_calendars` — POST /v1/icalendar-api/imported-calendars
- `guesty-pp-cli icalendar-api create_pause` — POST /v1/icalendar-api/imported-calendars/{id}/pause
- `guesty-pp-cli icalendar-api create_resume` — POST /v1/icalendar-api/imported-calendars/{id}/resume
- `guesty-pp-cli icalendar-api delete_exported_calendars` — DELETE /v1/icalendar-api/exported-calendars/{id}
- `guesty-pp-cli icalendar-api delete_imported_calendars` — DELETE /v1/icalendar-api/imported-calendars/{id}
- `guesty-pp-cli icalendar-api update_exported_calendars` — PUT /v1/icalendar-api/exported-calendars/{id}
- `guesty-pp-cli icalendar-api update_imported_calendars` — PUT /v1/icalendar-api/imported-calendars/{id}

**integrations** — Operations on integrations

- `guesty-pp-cli integrations create_integrations` — POST /v1/integrations
- `guesty-pp-cli integrations update_integrations` — PUT /v1/integrations/{id}

**listings.email** — Operations on listings.email

- `guesty-pp-cli listings.email` — POST /v1/listings.email

**marketing** — Operations on upsert

- `guesty-pp-cli marketing create_description_sets` — POST /v1/marketing/description-sets
- `guesty-pp-cli marketing delete_description_sets` — DELETE /v1/marketing/description-sets/{id}
- `guesty-pp-cli marketing update_description_sets` — PUT /v1/marketing/description-sets/{id}
- `guesty-pp-cli marketing update_languages` — PUT /v1/marketing/languages/{id}
- `guesty-pp-cli marketing update_upsert` — PUT /v1/marketing/fields/{id}/upsert

**owners** — Operations on bulk

- `guesty-pp-cli owners create_bulk` — POST /v1/owners/bulk
- `guesty-pp-cli owners create_documents` — POST /v1/owners/{id}/documents
- `guesty-pp-cli owners create_guest` — POST /v1/owners/{id}/guest
- `guesty-pp-cli owners create_owners` — POST /v1/owners
- `guesty-pp-cli owners delete_documents` — DELETE /v1/owners/{id}/documents/{id}
- `guesty-pp-cli owners delete_owners` — DELETE /v1/owners/{id}
- `guesty-pp-cli owners update_documents` — PATCH /v1/owners/{id}/documents/{id}
- `guesty-pp-cli owners update_owners` — PUT /v1/owners/{id}
- `guesty-pp-cli owners update_ownerships` — PUT /v1/owners/listings/{id}/ownerships

**payment-providers** — Operations on assign-listings

- `guesty-pp-cli payment-providers <id>` — POST /v1/payment-providers/{id}/assign-listings

**properties** — Operations on add

- `guesty-pp-cli properties create_add` — POST /v1/properties/spaces/unit-type/{id}/add
- `guesty-pp-cli properties create_edit` — POST /v1/properties/spaces/space/{id}/edit
- `guesty-pp-cli properties create_house_rules` — POST /v1/properties/house-rules
- `guesty-pp-cli properties create_remove` — POST /v1/properties/spaces/space/{id}/remove
- `guesty-pp-cli properties update_details` — PATCH /v1/properties/spaces/space/{id}/details
- `guesty-pp-cli properties update_unit_type` — PUT /v1/properties/house-rules/unit-type/{id}

**properties-api** — Operations on amenities

- `guesty-pp-cli properties-api create_complexes` — POST /v1/properties-api/complexes
- `guesty-pp-cli properties-api create_external_links` — POST /v1/properties-api/listing-settings/external-links/{id}
- `guesty-pp-cli properties-api create_group` — POST /v1/properties-api/groups/group
- `guesty-pp-cli properties-api create_order` — POST /v1/properties-api/property-photos/property-photos/{id}/order
- `guesty-pp-cli properties-api create_property_photos` — POST /v1/properties-api/property-photos/property-photos/{id}
- `guesty-pp-cli properties-api create_virtual_tour` — POST /v1/properties-api/property-media/virtual-tour/{id}
- `guesty-pp-cli properties-api delete_complexes` — DELETE /v1/properties-api/complexes/{id}
- `guesty-pp-cli properties-api delete_external_links` — DELETE /v1/properties-api/listing-settings/external-links/{id}/{id}
- `guesty-pp-cli properties-api delete_group` — DELETE /v1/properties-api/groups/group/{id}
- `guesty-pp-cli properties-api delete_virtual_tour` — DELETE /v1/properties-api/property-media/virtual-tour/{id}
- `guesty-pp-cli properties-api update_amenities` — PUT /v1/properties-api/amenities/{id}
- `guesty-pp-cli properties-api update_assign` — PUT /v1/properties-api/complexes/{id}/assign
- `guesty-pp-cli properties-api update_complexes` — PUT /v1/properties-api/complexes/{id}
- `guesty-pp-cli properties-api update_custom_fields` — PUT /v1/properties-api/custom-fields/{id}
- `guesty-pp-cli properties-api update_external_links` — PUT /v1/properties-api/listing-settings/external-links/{id}/{id}
- `guesty-pp-cli properties-api update_group` — PATCH /v1/properties-api/groups/group/{id}
- `guesty-pp-cli properties-api update_order` — PUT /v1/properties-api/listing-settings/external-links/{id}/order
- `guesty-pp-cli properties-api update_unassign` — PUT /v1/properties-api/complexes/{id}/unassign
- `guesty-pp-cli properties-api update_virtual_tour` — PUT /v1/properties-api/property-media/virtual-tour/{id}

**quotes** — Operations on quotes

- `guesty-pp-cli quotes create_coupons` — POST /v1/quotes/{id}/coupons
- `guesty-pp-cli quotes create_multiple` — POST /v1/quotes/multiple
- `guesty-pp-cli quotes create_quotes` — POST /v1/quotes

**rm-rate-plans-ext** — Operations on rate-plans

- `guesty-pp-cli rm-rate-plans-ext create_rate_plans` — POST /v1/rm-rate-plans-ext/rate-plans
- `guesty-pp-cli rm-rate-plans-ext delete_rate_plans` — DELETE /v1/rm-rate-plans-ext/rate-plans/{id}
- `guesty-pp-cli rm-rate-plans-ext update_rate_plans` — PUT /v1/rm-rate-plans-ext/rate-plans/{id}
- `guesty-pp-cli rm-rate-plans-ext update_rate_plans_2` — PATCH /v1/rm-rate-plans-ext/rate-plans/{id}

**saved-replies** — Operations on saved-replies

- `guesty-pp-cli saved-replies create_saved_replies` — POST /v1/saved-replies
- `guesty-pp-cli saved-replies update_saved_replies` — PUT /v1/saved-replies/{id}

**taxes** — Operations on taxes

- `guesty-pp-cli taxes create_taxes` — POST /v1/taxes
- `guesty-pp-cli taxes delete_taxes` — DELETE /v1/taxes/{id}
- `guesty-pp-cli taxes update_level_configurations` — PUT /v1/taxes/level-configurations
- `guesty-pp-cli taxes update_taxes` — PATCH /v1/taxes/{id}

**user-scope** — Operations on assign

- `guesty-pp-cli user-scope` — POST /v1/user-scope/assign

**users** — Operations on users

- `guesty-pp-cli users create_users` — POST /v1/users
- `guesty-pp-cli users delete_users` — DELETE /v1/users/{id}
- `guesty-pp-cli users update_users` — PUT /v1/users/{id}

**views** — Operations on views

- `guesty-pp-cli views create_views` — POST /v1/views
- `guesty-pp-cli views delete_views` — DELETE /v1/views/{id}
- `guesty-pp-cli views update_views` — PUT /v1/views/{id}

**webhooks** — Operations on webhooks

- `guesty-pp-cli webhooks create_webhooks` — POST /v1/webhooks
- `guesty-pp-cli webhooks delete_webhooks` — DELETE /v1/webhooks/{id}
- `guesty-pp-cli webhooks update_webhooks` — PUT /v1/webhooks/{id}


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
guesty-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Auth Setup

No authentication required.

Run `guesty-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  guesty-pp-cli additional-fees create_account --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success, and `--ignore-missing` only when a missing delete target should count as success

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
guesty-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
guesty-pp-cli feedback --stdin < notes.txt
guesty-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.guesty-pp-cli/feedback.jsonl`. They are never POSTed unless `GUESTY_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `GUESTY_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
guesty-pp-cli profile save briefing --json
guesty-pp-cli --profile briefing additional-fees create_account
guesty-pp-cli profile list --json
guesty-pp-cli profile show briefing
guesty-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `guesty-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add guesty-pp-mcp -- guesty-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which guesty-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   guesty-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `guesty-pp-cli <command> --help`.
