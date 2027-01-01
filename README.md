<h1 align="center">DevKit &amp; PortKit</h1>

<p align="center">
  <img src="./resource/devkit-portkit.png" alt="DevKit’s software catalog and PortKit’s local port list" width="100%">
</p>

<p align="center">
  <a href="./resource/devkit.png">View the DevKit Explore page</a> ·
  <a href="./resource/portkit.png">View the PortKit port list</a>
</p>

## Features

DevKit and PortKit are two standalone macOS apps. DevKit helps you set up your development environment. PortKit shows you which processes are using local ports.

### DevKit · Manage development tools

- **Find software** by name, category, vendor, or purpose. See how to install tools such as Visual Studio Code, GoLand, Postman, and pnpm.
- **Check your setup** in the Installed tab. Open desktop apps and see the paths and versions of command-line tools. Press `⌘R` to scan again.
- **Install tools from official sources.** DevKit selects the download for your Mac, checks published SHA-256 digests when available, and copies apps from DMG and ZIP files into Applications. PKG files open in macOS Installer. Git uses Apple’s Command Line Tools, and only AgentBar uses Homebrew. Track progress in Downloads.

### PortKit · Troubleshoot port conflicts

- **Find processes** listening on TCP ports or bound to local UDP ports that your account can access. Press `⌘F` to search by port number, process name, PID, or path. For example, search for `3000` to see which process is using that port and where it’s running.
- **Copy process details** by right-clicking a row. You can copy the local address, PID, project path, or executable path.
- **Free a port** by choosing **End Process**. Review all affected ports in the confirmation dialog. Once you confirm, PortKit asks the process to exit gracefully and checks whether the ports have been released.

## Installation

Both apps require macOS 13 or later and support Apple silicon and Intel Macs.

### Build from source

Install Go 1.27.3 and a Swift 6 toolchain. The first build requires an internet connection to download dependencies.

```sh
git clone https://github.com/lonewolfyx/devkit.git
cd devkit
make build
```

From the repository root, run the commands below to reveal the built apps in Finder. Drag the apps you want to install into the Applications folder.

```sh
open -R "packages/devkit/build/darwin-$(go env GOARCH)/DevKit.app"
open -R "packages/portkit/build/darwin-$(go env GOARCH)/PortKit.app"
```

### Maintain DevKit downloads

Edit [`downloadList`](packages/devkit/internal/devkit/sources.go) to update official release URLs, package formats, processor variants, or permitted redirect hosts. Match the product key in the [software catalog](packages/devkit/internal/devkit/catalog.go). Run `make check` for local tests. To check official release metadata and read the first 64 bytes of each package without installing anything, run `DEVKIT_ARCH=arm64 make live` and `DEVKIT_ARCH=amd64 make live`.

### Download a prebuilt app

Once a release is available, download the ZIP file for your app from [GitHub Releases](https://github.com/lonewolfyx/devkit/releases). Look for a filename that starts with `DevKit-` or `PortKit-` and ends with `-macOS-universal.zip`.

Unzip the archive and drag the `.app` into the Applications folder. Release builds use ad hoc signing and have not been notarized by Apple.
