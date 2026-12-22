// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R9", [Install and update on three platforms],
  materials: [Two release candidates tagged one after the other; the Mac, a Windows machine and a Linux machine (or UTM virtual machines); OpenTofu on each. About two hours.],
  lab([Tag the first candidate and wait for the release workflow.],
    cmd: ```sh
git tag -a v0.9.0-rc.1 -m "Rubix v0.9.0-rc.1" && git push origin v0.9.0-rc.1
```,
    see: [Installers for three platforms, `rubixd` archives, checksums and `latest.yml`, `latest-mac.yml`, `latest-linux.yml` on the pre-release.]),
  lab([Install on each platform the way the install notes say: the `.dmg` (right-click › Open), the `.exe` past SmartScreen, the AppImage and the `.deb`.],
    see: [Each starts and shows its version; Windows finds `tofu.exe` on PATH.],
    record: [Every warning the OS shows, word for word, to compare with the notes.]),
  lab([On Linux, check Secret Service; on Windows, Credential Manager; on each, open a diagram and Plan once.],
    cmd: ```sh
secret-tool lookup service app.rubix account rubix-state/kek-local | wc -c   # prints a length, never the key
```,
    see: [The state key on Linux; `app.rubix:rubix-state/kek-local` on Windows.]),
  lab([Tag the second candidate. On Windows and the AppImage, wait or press Check now.],
    see: [A banner that the new version is ready; Restart installs it; settings, connections and diagrams are kept.]),
  lab([On macOS and the `.deb`, press Check now; then turn automatic checks off.],
    see: [A banner that the new version is out, with Download opening its release page; no checks once off; Check now still works.]),
)
