# Fonts

The two faces of the Aperture sign-in surface (`web/src/styles/aperture-auth.css`),
self-hosted so the page keeps its typography offline and behind a firewall.

| File | Family | Source |
| --- | --- | --- |
| `schibsted-grotesk-latin.woff2` | Schibsted Grotesk | Google Fonts, variable (wght) |
| `schibsted-grotesk-latin-ext.woff2` | Schibsted Grotesk | Google Fonts, variable (wght) |
| `jetbrains-mono-latin.woff2` | JetBrains Mono | Google Fonts, variable (wght) |
| `jetbrains-mono-latin-ext.woff2` | JetBrains Mono | Google Fonts, variable (wght) |

Both families are licensed under the **SIL Open Font License, Version 1.1**, which
allows commercial use, modification and self-hosting. The files here are the
Google Fonts latin and latin-ext subsets, unmodified. The licence text is at
<https://openfontlicense.org/>; the copyright lines are the ones the fonts ship
with:

- Schibsted Grotesk — Copyright 2022 The Schibsted Grotesk Project Authors
  (<https://github.com/schibsted/schibsted-grotesk>)
- JetBrains Mono — Copyright 2020 The JetBrains Mono Project Authors
  (<https://github.com/JetBrains/JetBrainsMono>)

Each file is the variable cut, so one file covers every weight between 400 and
700 (Schibsted Grotesk) or 100 and 800 (JetBrains Mono); `aperture-fonts.css`
declares the `font-weight` range rather than repeating a file per weight.
