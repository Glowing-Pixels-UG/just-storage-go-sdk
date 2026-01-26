# Security Policy

## Supported Versions

We release patches for security vulnerabilities. Which versions are eligible for receiving such patches depends on the CVSS v3.0 Rating:

| Version | Supported          |
| ------- | ------------------ |
| Latest  | :white_check_mark: |
| < Latest | :x:                |

## Reporting a Vulnerability

Please report (suspected) security vulnerabilities to **[security@juststorage.io](mailto:security@juststorage.io)**. You will receive a response within 48 hours.

If the issue is confirmed, we will prepare a patch as soon as feasible; the exact timeline depends on complexity but historically we have shipped fixes within a few days.

Please include the following information in your report:

- Type of issue (e.g. buffer overflow, SQL injection, cross-site scripting, etc.)
- Full paths of source file(s) related to the manifestation of the issue
- The location of the affected source code (tag/branch/commit or direct URL)
- Any special configuration required to reproduce the issue
- Step-by-step instructions to reproduce the issue
- Proof-of-concept or exploit code (if possible)
- Impact of the issue, including how an attacker might exploit the issue

This information will help us triage your report more quickly.

## Disclosure Policy

When the security team receives a security bug report, we will assign it to a primary handler.

The primary handler will coordinate the fix and release process, involving the following steps:

1. Confirm the problem and determine the affected versions.
2. Audit code to find any potential similar problems.
3. Prepare fixes for all releases still under maintenance.

   These fixes will be released as quickly as possible to all users.

## Recognition

We recognize security researchers who help us keep users safe by reporting
vulnerabilities in accordance with this policy.

While we do not offer a formal bug bounty program, we appreciate the time
and effort of researchers who help us improve our security posture.
