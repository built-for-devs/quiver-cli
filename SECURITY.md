# Security

## Reporting a vulnerability

Report security issues privately through GitHub: **Security → Report a vulnerability** on this repository. Do not open a public issue.

Include what you found, how to reproduce it, and what it affects. You will get an acknowledgement and a plan for a fix.

## Scope

In scope: anything in this repository that could leak a token or workspace data, run a guarded action without the confirmation it requires, write to a workspace when the user asked for a read, or make the GitHub Action install a binary that does not match its published checksum.

The Quiver server and the web app have their own repositories and policies: https://github.com/built-for-devs/quiver.
