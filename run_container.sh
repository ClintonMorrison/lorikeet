#!/bin/bash

source version.sh

# Stop if any of these are missing. Without LORIKEET_PATH, data would be mounted from the wrong place.
: "${LORIKEET_PATH:?must be set to the host folder containing data, log and backup}"
: "${DOCKER_REGISTRY_PROJECTS:?must be set to the registry that build.sh pushes to}"
: "${LORIKEET_RECAPTCHA_SECRET:?must be set}"
export LORIKEET_RECAPTCHA_SECRET

# Must match the final WORKDIR in the Dockerfile. Otherwise, vaults are stored
# inside the container and are lost when it is removed.
CONTAINER_PATH="/app"

docker run -d \
  --name lorikeet \
  --restart unless-stopped \
  -p "8020:80" \
  -e LORIKEET_RECAPTCHA_SECRET \
  -v "$LORIKEET_PATH/data:$CONTAINER_PATH/data" \
  -v "$LORIKEET_PATH/log:$CONTAINER_PATH/log" \
  -v "$LORIKEET_PATH/backup:$CONTAINER_PATH/backup" \
  "$DOCKER_REGISTRY_PROJECTS/lorikeet:$VERSION"
