// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R13", [Shared state and the deployer role (session C)],
  materials: [The *State storage (personal)* and *(enterprise)* templates; the *Rubix deployer role* template; the Mac and the Linux machine with the same build; a test service principal with a secret, a certificate and an OIDC credential; a diagram with a blob account and an SMB share. One evening.],
  lab([Deploy *State storage (personal)*. In a deployed diagram's Settings › State, set the account, container and Key Vault key, then Plan.],
    see: [The container, versioning, soft delete and the `state` key in the portal; the log says "moved … to Azure Storage"; the local `.rbxstate` is gone; no changes.]),
  lab([Look at what's stored, and who could read it.],
    cmd: ```sh
az storage blob download --account-name <account> -c tfstate -n <diagram id>.rbxstate --auth-mode login -f /tmp/s.bin
head -c 200 /tmp/s.bin | xxd | head -3   # ciphertext, no JSON
```,
    see: [No readable JSON; the Key Vault's logs in the workspace show the unwrap. Without Key Vault Crypto User, a run fails with a clear message.]),
  lab([Start a Deploy on the Mac and, while it runs, on the Linux machine. Then kill `rubixd` on the Mac mid-run and wait a minute.],
    see: [The second machine is told who holds the lock; after the kill, the lock lapses within about 60 seconds.]),
  lab([Settings › State › *State now*: Restore an earlier state, then Force unlock a stale lock.],
    see: [Both ask for the diagram's name and appear in the deploy log; the restored state has the next serial.]),
  lab([Break the state account on purpose (turn on keys, turn off versioning) and Review; Deploy a production and a development diagram. Then remove your Reader role on the account.],
    see: [Findings in Review; the production Deploy stops, the development one warns; a "can't see" warning and the run continues.]),
  lab([Deploy the deployer-role template as Owner; assign *Rubix Deployer* to the test service principal and drop its Contributor. Add connections for it by secret, certificate and OIDC, and deploy the blob-and-share diagram with each.],
    cmd: ```sh
rubixd state pull <key> --decrypt | grep -c primary_access_key   # 0
```,
    see: [Every sign-in method gets Storage and Key Vault tokens; the deploy succeeds; no storage keys in state; grants, custom roles and locks still deploy.]),
  lab([Deploy *State storage (enterprise)*, check its locks and logs, then destroy everything and delete the service principal.],
    cmd: ```sh
az ad sp delete --id <appId>
az group list --query "[].name" -o tsv
```,
    see: [Delete locks on both groups and blob reads and key unwraps in the workspace; then no test groups left.]),
)
