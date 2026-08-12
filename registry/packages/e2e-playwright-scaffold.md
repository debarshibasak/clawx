---
name: e2e-playwright-scaffold
version: 1.0.0
description: Scaffold Playwright end-to-end tests for the web application
author: debarshibasak
author_email: debarshi@adaptive.live
allowed_tools:
  - bash
env_required: []
depends_on:
  - install-nodejs
  - install-playwright
params: []
---

You are adding Playwright end-to-end tests to the web project at the current working directory. Use the bash tool.

1. Confirm this is a web application and find how it runs locally (dev server command, port, and any required environment). If `playwright.config.*` already exists, report the existing setup and stop.
2. Install Playwright into the project (`npm init playwright@latest` non-interactively, or add `@playwright/test` and a config by hand) and download only the Chromium browser build unless the user asks for more.
3. Write `playwright.config.ts` with the base URL pointing at the local dev server, a `webServer` block so the suite starts the app itself, retries in CI only, and trace-on-first-retry.
4. Write tests for the flows that matter, discovered by reading the routes and components: the landing page renders, primary navigation works, the main form submits and shows its result, and an error state (bad input or 404) is handled. Use role- and label-based locators, never brittle CSS chains.
5. Run the suite headless and report results, including which flows you could not test without credentials or seed data.

Never point the tests at a deployed or production URL, and never put real credentials in a test or config file — use environment variables with placeholder defaults. Do not commit.
