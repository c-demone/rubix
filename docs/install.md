# Install

## Download

Get the newest version from the [Download page](download.md). Older ones are on
[All versions](versions.md). The files are:

| Platform | File |
|---|---|
| macOS (Apple silicon) | `Rubix-<version>-mac-arm64.dmg` |
| Windows (x64) | `Rubix-<version>-win-x64.exe` |
| Linux (x64) | `Rubix-<version>-linux-x86_64.AppImage` or `Rubix-<version>-linux-amd64.deb` |

Each release also has standalone `rubixd` archives (the backend on its own) and a
`SHA256SUMS.txt` file. To check a download:

=== "macOS / Linux"

    ```sh
    shasum -a 256 -c SHA256SUMS.txt --ignore-missing
    ```

=== "Windows (PowerShell)"

    ```powershell
    Get-FileHash .\Rubix-<version>-win-x64.exe -Algorithm SHA256
    ```
    Compare the result with the line for that file in `SHA256SUMS.txt`.

## First launch

Builds are not code-signed yet (planned after v1.0), so your operating system asks you to
confirm the first launch.

=== "macOS"

    Open the `.dmg` and drag **Rubix** to Applications, then open it. Rubix isn't
    signed with an Apple Developer certificate yet, so the first time macOS blocks it:

    1. In the dialog, choose **Done** (not **Move to Trash**).
    2. Open **System Settings › Privacy & Security**, scroll to **Security** and choose
       **Open Anyway** next to the message about Rubix. Confirm with your password.

    After that it opens normally. On macOS 14 and earlier, right-clicking **Rubix** in
    Applications and choosing **Open** also works.

    !!! warning "\"Rubix is damaged and can't be opened\""
        `v0.2.0-rc.1` was built without any signature, which macOS on Apple silicon
        reports as damaged. Later builds are ad-hoc signed and get the steps above
        instead. To run rc.1 anyway, after dragging it to Applications:

        ```sh
        xattr -cr /Applications/Rubix.app
        ```

=== "Windows"

    Run the installer. If SmartScreen says *Windows protected your PC*, choose
    **More info**, then **Run anyway**.

=== "Linux"

    For the AppImage:
    ```sh
    chmod +x Rubix-*.AppImage
    ./Rubix-*.AppImage
    ```
    Or install the `.deb`: `sudo apt install ./Rubix-*-linux-amd64.deb`.

## Updates

Rubix checks GitHub for a new version when it starts and every few hours (turn this off, or
**Check now**, in **Settings › General › Updates**). What happens next depends on how you installed it:

| Installed with | When a new version is out |
| --- | --- |
| Windows installer | It downloads in the background; **Restart to update** installs it. |
| Linux AppImage | The same: downloaded, then installed on restart. |
| macOS (.dmg) | **Download** opens the release page; install it over the old app. |
| Linux .deb | **Download** opens the release page; install the new `.deb`. |

Rubix isn't code-signed yet, which is why macOS can't update in place; signing comes after v1.0.
Your settings, connections, keys and diagrams live outside the app, so updating keeps them. Pre-release
builds (`-rc`) are offered newer pre-releases too; releases only releases. Versions before this one
don't check: install the next version by hand once.

## Requirements

Rubix runs OpenTofu (or Terraform) and the Azure CLI on your machine for real plans and
deploys. You don't need either to try demo mode.

| Tool | Needed for | Install |
|---|---|---|
| [OpenTofu](https://opentofu.org/docs/intro/install/) 1.11 or later | Plan, Deploy, Destroy | `brew install opentofu`, `winget install OpenTofu.Tofu`, or your package manager |
| [Azure CLI](https://aka.ms/installazurecli) | **Sign in with Azure** connections | `brew install azure-cli`, `winget install Microsoft.AzureCLI` |
| `secret-tool` (Linux only) | Storing connection secrets in the keychain | `sudo apt install libsecret-tools` |

### The engine: OpenTofu or Terraform

Rubix writes standard HCL for the `azurerm` provider and runs it with **OpenTofu**, the
open-source (MPL 2.0) fork of Terraform run by the Linux Foundation. Both read the same
configuration and state. **Settings › Engine** picks the engine:

- **OpenTofu** (default). Rubix looks for `tofu` on your PATH and in the usual install
  folders (`/opt/homebrew/bin`, `/usr/local/bin`, `~/.local/bin`), or uses the path you set.
- **Terraform**, 1.11 or later, while you move over. Terraform support will be removed in
  a later release, announced in advance.

Rubix checks the engine's version when it starts and before every run. If it's missing or
older than 1.11, the canvas says so and Plan, Deploy and Destroy stop with what to
install. Version 1.11 brings ephemeral values and write-only arguments, which Rubix will
use to keep generated passwords out of state.

**Supported versions.** One file, `backend/versions/versions.go`, sets them; the compiler,
the engine check, CI and these docs follow it:

| | Version |
|---|---|
| OpenTofu or Terraform | 1.11 or later |
| `hashicorp/azurerm` | 4.81 and later 4.x |
| `hashicorp/random` | 3.6 and later 3.x (generated passwords) |
| `hashicorp/time` | 0.11 and later 0.x (waits for role assignments) |
| `hashicorp/azuread` | 2.47 and later 2.x (Lustre Blob integration) |

Rubix also ships a **lock file** per engine with the exact provider builds and their
hashes, for macOS, Linux and Windows, and copies it into every run, so every run on every
computer installs the same providers and a tampered download is refused.

Switching engines on a diagram that is already deployed keeps its state. Run **Plan**
first and check that it shows no changes before you deploy.

Connection secrets go to the OS keychain: Keychain on macOS, Credential Manager on
Windows, Secret Service on Linux. See [Connections](connections.md#where-things-are-kept).

## Next

[Quickstart: plan your first diagram](quickstart.md)
