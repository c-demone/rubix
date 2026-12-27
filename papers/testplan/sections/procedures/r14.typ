// SPDX-License-Identifier: AGPL-3.0-only
#import "../../theme.typ": *

#procedure("R14", [Web app, images and scale-set sign-in (session D)],
  materials: [The *Small-business web app* template as shipped; a Compute Gallery and one image version, made from a B1s VM that is then deleted; a Marketplace image whose plan has no software charge; a group for Entra sign-in. About two hours.],
  lab([Open the template before deploying.],
    see: [Budget pill USD 200, cost around USD 140 a month, and only the two 443 exposure notes in Review.]),
  lab([Deploy. On both servers, serve a test page with a self-signed certificate; then from the Mac try the load balancer's address.],
    cmd: ```sh
curl -k https://<lb ip>        # the page
curl -m 5 http://<lb ip>       # no answer
nc -zv -w 3 <lb ip> 22         # no answer
```,
    see: [HTTPS answers; HTTP and SSH don't.]),
  lab([Stop one server in the portal and reload; on a server, read a Key Vault secret with its identity.],
    cmd: ```sh
az login --identity && az keyvault secret show --vault-name kv-shop -n <name> --query name
```,
    see: [The site stays up; the secret's name comes back.]),
  lab([Point a VM at the gallery version before it's replicated to Canada Central, and Deploy; then replicate it and Deploy again.],
    see: [`preflight.image` stops the first Deploy; the second boots the image.]),
  lab([A Marketplace image with a plan, terms not yet accepted: Deploy with *accept* off, then on. Open a second diagram with *accept* on.],
    see: [An error, then a deploy that creates the agreement; the second diagram is told to turn accept off.]),
  lab([A 1-instance B1s scale set with Entra sign-in for your group; sign in from a VM in the same network or through Bastion. Then Destroy everything.],
    cmd: ```sh
az ssh vm --ip <instance IP>
```,
    see: [An Entra sign-in to the instance; then `az group exists` is `false` for every group.]),
)
