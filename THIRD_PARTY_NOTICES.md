# Third-party notices

Fish.audio Wrapper includes or links the following third-party components. The copied license texts apply to those components; the project itself has no license file yet.

## Go dependencies

| Component | Version | License | Text |
|---|---|---|---|
| [Wails](https://github.com/wailsapp/wails) | v2.17.1 | MIT | [WAILS-MIT.txt](licenses/WAILS-MIT.txt) |
| [go-keyring](https://github.com/zalando/go-keyring) | v0.2.6 | MIT | [ZALANDO-KEYRING-MIT.txt](licenses/ZALANDO-KEYRING-MIT.txt) |
| [wincred](https://github.com/danieljoos/wincred) | v1.2.2 | MIT | [WINCRED-MIT.txt](licenses/WINCRED-MIT.txt) |
| [go-webview2](https://github.com/wailsapp/go-webview2) | v1.0.22 | MIT | [GO-WEBVIEW2-MIT.txt](licenses/GO-WEBVIEW2-MIT.txt) |
| [go-winloader](https://github.com/jchv/go-winloader) | 2021-07-11 | ISC | [GO-WINLOADER-ISC.txt](licenses/GO-WINLOADER-ISC.txt) |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) | v0.48.0 | BSD 3-Clause | [X-SYS-BSD-3-CLAUSE.txt](licenses/X-SYS-BSD-3-CLAUSE.txt) |
| [golang.org/x/image](https://pkg.go.dev/golang.org/x/image) | v0.41.0 | BSD 3-Clause | [X-IMAGE-BSD-3-CLAUSE.txt](licenses/X-IMAGE-BSD-3-CLAUSE.txt) |

Additional Go modules listed in `go.sum` are transitive build dependencies. Their license metadata remains available from the respective module repositories through `go mod download`.

## Fonts

**Onest** by the Onest Project Authors is licensed under the SIL Open Font License, Version 1.1. The complete license is stored at [frontend/assets/fonts/OFL.txt](frontend/assets/fonts/OFL.txt).

## Icons

**Lucide** is licensed under the ISC License. The complete license is stored at [frontend/assets/LUCIDE-LICENSE.txt](frontend/assets/LUCIDE-LICENSE.txt).

## Platform components

Microsoft Edge WebView2 Runtime is a separately installed Microsoft component and is not distributed with this repository. Fish Audio is accessed through its public HTTP API; no Fish Audio code or model files are bundled.
