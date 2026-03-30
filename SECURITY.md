# Security Policy

## Supported Scope

Reef is an operational service and may handle:

- session metadata
- message content
- tool call parameters and results
- model usage and pricing data
- access tokens configured by operators

Treat security issues accordingly.

## Reporting a Vulnerability

Please do not disclose security issues in public issues or pull requests.

Instead, report them privately to the maintainers with:

- a clear description of the issue
- affected versions or commit ranges when known
- reproduction steps or proof of concept
- impact assessment
- suggested mitigation if available

If a private contact channel is not yet published for the project, contact the repository owner directly and request a secure reporting path before sharing full details.

## Response Expectations

Maintainers should aim to:

- acknowledge receipt quickly
- confirm impact and reproduction
- prepare a fix and release plan
- document any required user action

## Good Practices for Contributors

- do not log secrets unnecessarily
- avoid broadening token or file access without a clear reason
- document any new network listener, credential, or persistence path
- call out changes that affect operator trust boundaries
