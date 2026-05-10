# Guesty CLI

Discovered API spec for guesty (crowd-sniff)

Printed by [@PiersThackray](https://github.com/PiersThackray) (DigiGrowthAgency).

## Install

The recommended path installs both the `guesty-pp-cli` binary and the `pp-guesty` agent skill in one shot:

```bash
npx -y @mvanhorn/printing-press install guesty
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install guesty --cli-only
```


### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/guesty-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-guesty --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-guesty --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-guesty skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-guesty. The skill defines how its required CLI can be installed.
```

## Quick Start

### 1. Install

See [Install](#install) above.

### 3. Verify Setup

```bash
guesty-pp-cli doctor
```

This checks your configuration and credentials.

### 4. Try Your First Command

```bash
guesty-pp-cli additional-fees create_account
```

## Usage

Run `guesty-pp-cli --help` for the full command reference and flag list.

## Commands

### additional-fees

Operations on account

- **`guesty-pp-cli additional-fees create_account`** - POST /v1/additional-fees/account
- **`guesty-pp-cli additional-fees create_amount`** - POST /v1/additional-fees/quotes/{id}/amount
- **`guesty-pp-cli additional-fees create_listing`** - POST /v1/additional-fees/listing/{id}
- **`guesty-pp-cli additional-fees create_upsells`** - POST /v1/additional-fees/inquiries/{id}/upsells
- **`guesty-pp-cli additional-fees delete_additional_fees`** - DELETE /v1/additional-fees/{id}
- **`guesty-pp-cli additional-fees update_additional_fees`** - PATCH /v1/additional-fees/{id}

### address

Operations on geocode

- **`guesty-pp-cli address create_geocode`** - POST /v1/address/geocode
- **`guesty-pp-cli address update_complex`** - PUT /v1/address/{id}/update/complex
- **`guesty-pp-cli address update_update`** - PUT /v1/address/{id}/update

### availability-pricing

Operations on listings

- **`guesty-pp-cli availability-pricing update_listings`** - PUT /v1/availability-pricing/api/calendar/listings/{id}

### channel-commission

Operations on account

- **`guesty-pp-cli channel-commission update_account`** - PUT /v1/channel-commission/account
- **`guesty-pp-cli channel-commission update_listings`** - PUT /v1/channel-commission/listings

### contacts

Operations on contacts

- **`guesty-pp-cli contacts create_contacts`** - POST /v1/contacts
- **`guesty-pp-cli contacts delete_contacts`** - DELETE /v1/contacts/{id}
- **`guesty-pp-cli contacts update_contacts`** - PUT /v1/contacts/{id}

### expenses-api

Operations on expenses

- **`guesty-pp-cli expenses-api create_attachments`** - POST /v1/expenses-api/expenses/{id}/attachments
- **`guesty-pp-cli expenses-api create_expenses`** - POST /v1/expenses-api/expenses
- **`guesty-pp-cli expenses-api delete_attachments`** - DELETE /v1/expenses-api/expenses/{id}/attachments/{id}

### guests

Operations on payment-methods

- **`guesty-pp-cli guests create_payment_methods`** - POST /v1/guests/{id}/payment-methods

### icalendar-api

Operations on exported-calendars

- **`guesty-pp-cli icalendar-api create_exported_calendars`** - POST /v1/icalendar-api/exported-calendars
- **`guesty-pp-cli icalendar-api create_imported_calendars`** - POST /v1/icalendar-api/imported-calendars
- **`guesty-pp-cli icalendar-api create_pause`** - POST /v1/icalendar-api/imported-calendars/{id}/pause
- **`guesty-pp-cli icalendar-api create_resume`** - POST /v1/icalendar-api/imported-calendars/{id}/resume
- **`guesty-pp-cli icalendar-api delete_exported_calendars`** - DELETE /v1/icalendar-api/exported-calendars/{id}
- **`guesty-pp-cli icalendar-api delete_imported_calendars`** - DELETE /v1/icalendar-api/imported-calendars/{id}
- **`guesty-pp-cli icalendar-api update_exported_calendars`** - PUT /v1/icalendar-api/exported-calendars/{id}
- **`guesty-pp-cli icalendar-api update_imported_calendars`** - PUT /v1/icalendar-api/imported-calendars/{id}

### integrations

Operations on integrations

- **`guesty-pp-cli integrations create_integrations`** - POST /v1/integrations
- **`guesty-pp-cli integrations update_integrations`** - PUT /v1/integrations/{id}

### listings.email

Operations on listings.email

- **`guesty-pp-cli listings.email create_listings.email`** - POST /v1/listings.email

### marketing

Operations on upsert

- **`guesty-pp-cli marketing create_description_sets`** - POST /v1/marketing/description-sets
- **`guesty-pp-cli marketing delete_description_sets`** - DELETE /v1/marketing/description-sets/{id}
- **`guesty-pp-cli marketing update_description_sets`** - PUT /v1/marketing/description-sets/{id}
- **`guesty-pp-cli marketing update_languages`** - PUT /v1/marketing/languages/{id}
- **`guesty-pp-cli marketing update_upsert`** - PUT /v1/marketing/fields/{id}/upsert

### owners

Operations on bulk

- **`guesty-pp-cli owners create_bulk`** - POST /v1/owners/bulk
- **`guesty-pp-cli owners create_documents`** - POST /v1/owners/{id}/documents
- **`guesty-pp-cli owners create_guest`** - POST /v1/owners/{id}/guest
- **`guesty-pp-cli owners create_owners`** - POST /v1/owners
- **`guesty-pp-cli owners delete_documents`** - DELETE /v1/owners/{id}/documents/{id}
- **`guesty-pp-cli owners delete_owners`** - DELETE /v1/owners/{id}
- **`guesty-pp-cli owners update_documents`** - PATCH /v1/owners/{id}/documents/{id}
- **`guesty-pp-cli owners update_owners`** - PUT /v1/owners/{id}
- **`guesty-pp-cli owners update_ownerships`** - PUT /v1/owners/listings/{id}/ownerships

### payment-providers

Operations on assign-listings

- **`guesty-pp-cli payment-providers create_assign_listings`** - POST /v1/payment-providers/{id}/assign-listings

### properties

Operations on add

- **`guesty-pp-cli properties create_add`** - POST /v1/properties/spaces/unit-type/{id}/add
- **`guesty-pp-cli properties create_edit`** - POST /v1/properties/spaces/space/{id}/edit
- **`guesty-pp-cli properties create_house_rules`** - POST /v1/properties/house-rules
- **`guesty-pp-cli properties create_remove`** - POST /v1/properties/spaces/space/{id}/remove
- **`guesty-pp-cli properties update_details`** - PATCH /v1/properties/spaces/space/{id}/details
- **`guesty-pp-cli properties update_unit_type`** - PUT /v1/properties/house-rules/unit-type/{id}

### properties-api

Operations on amenities

- **`guesty-pp-cli properties-api create_complexes`** - POST /v1/properties-api/complexes
- **`guesty-pp-cli properties-api create_external_links`** - POST /v1/properties-api/listing-settings/external-links/{id}
- **`guesty-pp-cli properties-api create_group`** - POST /v1/properties-api/groups/group
- **`guesty-pp-cli properties-api create_order`** - POST /v1/properties-api/property-photos/property-photos/{id}/order
- **`guesty-pp-cli properties-api create_property_photos`** - POST /v1/properties-api/property-photos/property-photos/{id}
- **`guesty-pp-cli properties-api create_virtual_tour`** - POST /v1/properties-api/property-media/virtual-tour/{id}
- **`guesty-pp-cli properties-api delete_complexes`** - DELETE /v1/properties-api/complexes/{id}
- **`guesty-pp-cli properties-api delete_external_links`** - DELETE /v1/properties-api/listing-settings/external-links/{id}/{id}
- **`guesty-pp-cli properties-api delete_group`** - DELETE /v1/properties-api/groups/group/{id}
- **`guesty-pp-cli properties-api delete_virtual_tour`** - DELETE /v1/properties-api/property-media/virtual-tour/{id}
- **`guesty-pp-cli properties-api update_amenities`** - PUT /v1/properties-api/amenities/{id}
- **`guesty-pp-cli properties-api update_assign`** - PUT /v1/properties-api/complexes/{id}/assign
- **`guesty-pp-cli properties-api update_complexes`** - PUT /v1/properties-api/complexes/{id}
- **`guesty-pp-cli properties-api update_custom_fields`** - PUT /v1/properties-api/custom-fields/{id}
- **`guesty-pp-cli properties-api update_external_links`** - PUT /v1/properties-api/listing-settings/external-links/{id}/{id}
- **`guesty-pp-cli properties-api update_group`** - PATCH /v1/properties-api/groups/group/{id}
- **`guesty-pp-cli properties-api update_order`** - PUT /v1/properties-api/listing-settings/external-links/{id}/order
- **`guesty-pp-cli properties-api update_unassign`** - PUT /v1/properties-api/complexes/{id}/unassign
- **`guesty-pp-cli properties-api update_virtual_tour`** - PUT /v1/properties-api/property-media/virtual-tour/{id}

### quotes

Operations on quotes

- **`guesty-pp-cli quotes create_coupons`** - POST /v1/quotes/{id}/coupons
- **`guesty-pp-cli quotes create_multiple`** - POST /v1/quotes/multiple
- **`guesty-pp-cli quotes create_quotes`** - POST /v1/quotes

### rm-rate-plans-ext

Operations on rate-plans

- **`guesty-pp-cli rm-rate-plans-ext create_rate_plans`** - POST /v1/rm-rate-plans-ext/rate-plans
- **`guesty-pp-cli rm-rate-plans-ext delete_rate_plans`** - DELETE /v1/rm-rate-plans-ext/rate-plans/{id}
- **`guesty-pp-cli rm-rate-plans-ext update_rate_plans`** - PUT /v1/rm-rate-plans-ext/rate-plans/{id}
- **`guesty-pp-cli rm-rate-plans-ext update_rate_plans_2`** - PATCH /v1/rm-rate-plans-ext/rate-plans/{id}

### saved-replies

Operations on saved-replies

- **`guesty-pp-cli saved-replies create_saved_replies`** - POST /v1/saved-replies
- **`guesty-pp-cli saved-replies update_saved_replies`** - PUT /v1/saved-replies/{id}

### taxes

Operations on taxes

- **`guesty-pp-cli taxes create_taxes`** - POST /v1/taxes
- **`guesty-pp-cli taxes delete_taxes`** - DELETE /v1/taxes/{id}
- **`guesty-pp-cli taxes update_level_configurations`** - PUT /v1/taxes/level-configurations
- **`guesty-pp-cli taxes update_taxes`** - PATCH /v1/taxes/{id}

### user-scope

Operations on assign

- **`guesty-pp-cli user-scope create_assign`** - POST /v1/user-scope/assign

### users

Operations on users

- **`guesty-pp-cli users create_users`** - POST /v1/users
- **`guesty-pp-cli users delete_users`** - DELETE /v1/users/{id}
- **`guesty-pp-cli users update_users`** - PUT /v1/users/{id}

### views

Operations on views

- **`guesty-pp-cli views create_views`** - POST /v1/views
- **`guesty-pp-cli views delete_views`** - DELETE /v1/views/{id}
- **`guesty-pp-cli views update_views`** - PUT /v1/views/{id}

### webhooks

Operations on webhooks

- **`guesty-pp-cli webhooks create_webhooks`** - POST /v1/webhooks
- **`guesty-pp-cli webhooks delete_webhooks`** - DELETE /v1/webhooks/{id}
- **`guesty-pp-cli webhooks update_webhooks`** - PUT /v1/webhooks/{id}


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
guesty-pp-cli additional-fees create_account

# JSON for scripting and agents
guesty-pp-cli additional-fees create_account --json

# Filter to specific fields
guesty-pp-cli additional-fees create_account --json --select id,name,status

# Dry run — show the request without sending
guesty-pp-cli additional-fees create_account --dry-run

# Agent mode — JSON + compact + no prompts in one flag
guesty-pp-cli additional-fees create_account --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries and `--ignore-missing` to delete retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Use with Claude Code

Install the focused skill — it auto-installs the CLI on first invocation:

```bash
npx skills add mvanhorn/printing-press-library/cli-skills/pp-guesty -g
```

Then invoke `/pp-guesty <query>` in Claude Code. The skill is the most efficient path — Claude Code drives the CLI directly without an MCP server in the middle.

<details>
<summary>Use as an MCP server in Claude Code (advanced)</summary>

If you'd rather register this CLI as an MCP server in Claude Code, install the MCP binary first:


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Then register it:

```bash
claude mcp add guesty guesty-pp-mcp
```

</details>

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/guesty-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `GUESTY_CLIENT_ID` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "guesty": {
      "command": "guesty-pp-mcp",
      "env": {
        "GUESTY_CLIENT_ID": "<your-key>"
      }
    }
  }
}
```

</details>

## Health Check

```bash
guesty-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/guesty-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `GUESTY_CLIENT_ID` | per_call | Yes |  |
| `GUESTY_CLIENT_SECRET` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `guesty-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $GUESTY_CLIENT_ID`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

## HTTP Transport

This CLI uses Chrome-compatible HTTP transport for browser-facing endpoints. It does not require a resident browser process for normal API calls.

---

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
