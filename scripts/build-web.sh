#!/bin/sh
set -eu
cp web/src/app.js web/assets/app.js
node --check web/assets/app.js
