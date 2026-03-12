# This script is for testing the app locally
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o=./bin/app ./cmd/app
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o=./bin/worker ./cmd/worker
cp .env.example ./bin/.env
mkdir -p ./bin/config
cp ./config/config.yml ./bin/config/config.yml
mkdir -p logs
[ ! -f ./bin/logs/seahorse.log ] && touch ./bin/logs/seahorse.log
chmod a+rwx ./bin/app
chmod a+rwx ./bin/worker
sudo cp ./scripts/seahorse-app-debug.service /etc/systemd/system
sudo cp ./scripts/seahorse-worker-debug.service /etc/systemd/system
sudo systemctl enable seahorse-app-debug 
sudo systemctl enable seahorse-worker-debug 
sudo systemctl restart seahorse-app-debug
sudo systemctl restart seahorse-worker-debug 
