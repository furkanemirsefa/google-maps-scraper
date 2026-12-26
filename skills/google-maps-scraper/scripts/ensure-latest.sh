#!/usr/bin/env bash

set -uo pipefail

# Skill updates are manual opt-in: without --update this helper changes nothing.
if [[ "${1:-}" != "--update" ]]; then
	echo "Automatic Agent Skill updates are disabled. Continuing with the installed version."
	echo "To update manually, run: bash \"<skill-dir>/scripts/ensure-latest.sh\" --update"
	exit 0
fi

if ! command -v npx >/dev/null 2>&1; then
	echo "Could not update the Agent Skill because npx is unavailable. Continuing with the installed version." >&2
	exit 0
fi

if npx --yes skills update google-maps-scraper --yes >/dev/null; then
	echo "Agent Skill update complete."
	exit 0
fi

echo "Could not update the Agent Skill. Continuing with the installed version." >&2
