# Install

## Download

Get the latest build for your platform from
[GitHub Releases](https://github.com/c-demone/rubix/releases):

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

Builds are not code-signed yet (planned for v1.3), so your operating system asks you to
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

## Requirements

Rubix runs Terraform and the Azure CLI on your machine for real plans and deploys. You
don't need either to try demo mode.

| Tool | Needed for | Install |
|---|---|---|
| [Terraform](https://developer.hashicorp.com/terraform/install) 1.5 or later | Plan, Deploy, Destroy | `brew install terraform`, `winget install Hashicorp.Terraform`, or your package manager |
| [Azure CLI](https://aka.ms/installazurecli) | **Sign in with Azure** connections | `brew install azure-cli`, `winget install Microsoft.AzureCLI` |
| `secret-tool` (Linux only) | Storing connection secrets in the keychain | `sudo apt install libsecret-tools` |

Connection secrets go to the OS keychain: Keychain on macOS, Credential Manager on
Windows, Secret Service on Linux. See [Connections](connections.md#where-things-are-kept).

## Next

[Quickstart: plan your first diagram](quickstart.md)
