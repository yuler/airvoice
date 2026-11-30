---
title: WWW landing redesign
status: accepted
date: 2026-03-01
---

# WWW landing redesign

Redesign the Airvoice marketing site homepage, add Japanese, and make download CTAs point at the latest release assets (and TestFlight for iOS).

## Goals

- Reset the homepage layout into fewer, clearer sections that work on phones.
- Add Japanese (`/ja/`) for UI strings and all five docs pages.
- Desktop / CLI / Android buttons download the latest release file directly — no intermediate Releases page hop for the primary CTA.
- iOS CTAs open the public TestFlight invite (`https://testflight.apple.com/join/BUEW184x`).
- Keep `DESIGN.md` tokens (monochrome + accent blue, light/dark). Docs page chrome (sidebar, TOC) stays; shared Header/Footer update with the rest of the site.

## Homepage structure

Five sections, top to bottom:

1. **Hero** — brand, title, one subtitle, primary CTA for the visitor's device, secondary CTA, short trust points, intro video inline.
2. **How it works** — existing diagram plus three numbered steps.
3. **Download** — PC card (OS tabs, desktop + CLI) and Mobile card (Android APK + TestFlight, with source-build fallback link).
4. **Features** — five capability cards.
5. **Footer** — product / resources links; product download links jump to `#download`.

Removed as standalone sections: Get Started cards, Works Everywhere platform strip, and the old hero device mock collage.

## Device-aware CTAs

Client-side detection (after mount) picks the Hero primary button:

| Device  | Primary CTA                                      |
|---------|--------------------------------------------------|
| iOS     | TestFlight invite                                |
| Android | Direct APK URL                                   |
| macOS   | `.dmg` (install script also shown in Download)   |
| Windows | Setup `.exe`                                     |
| Linux   | `.deb` (format/arch switchers in Download)       |
| Unknown | Scroll to `#download`                            |

On phones, the mobile card sorts first and PC installers stay available with a “copy this page link” helper.

## Direct asset URLs

Version comes from build-time `AIRVOICE_VERSION` / latest `v*` tag (existing `astro.config.mjs` + `__APP_VERSION__`). Asset names match the current MyGo release pipeline, for example:

- Desktop: `airvoice-{ver}.dmg`, `airvoice-setup-{ver}-amd64.exe`, `airvoice_{ver}_{arch}.deb` / rpm / tar.gz
- Android: `airvoice-android-{ver}.apk`
- CLI Windows binary for the Windows tab; macOS/Linux CLI via `install.sh`

“Other desktop versions” and footer links that bounced through `/releases/latest` are gone. Footer keeps one GitHub Releases entry for browsing history.

## Internationalization

- Locales: `zh` (default, no prefix), `en` (`/en/`), `ja` (`/ja/`).
- Language control is a three-way menu (no browser auto-redirect).
- UI copy lives under `www/src/i18n/locales/{zh,en,ja}.ts`.
- Docs: translate all five pages under `www/src/content/docs/ja/`.
- `hreflang` alternates on every page.

## Out of scope

- Docs sidebar / TOC / prose layout redesign.
- Changing release packaging or TestFlight seat limits.
- Auto locale detection.
