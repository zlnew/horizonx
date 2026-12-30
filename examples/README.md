# HorizonX demo applications

Each folder is an independent Go module and build context. Select the app directory as the project root when deploying from this repository. Keep existing standalone deployments on their current URLs until you can switch their build context.

| Folder | Purpose | Compose port |
| --- | --- | --- |
| guestbook | Accept and display messages | 8001 |
| status-page | Check the other two services | 8002 |
| event-worker | Generate background events | 8003 |

Each service exposes `/health`. Set `GUESTBOOK_URL` and `WORKER_URL` on the status page to health URLs it can reach. The Compose defaults assume the containers share a network. For a local test, run each service from its own directory with `go run .` and use loopback URLs with the corresponding ports. Use a trusted test network and synthetic data.

Run `go test ./...` and `go build -o /dev/null .` inside each directory. The parent module's tests skip nested Go modules.
