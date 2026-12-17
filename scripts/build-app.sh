#!/usr/bin/env bash

git clone https://github.com/JeremyQuek/MacOS-NBTExplorer nbteditor && cd nbteditor && ./scripts/precheck.sh && ./scripts/setup.sh -y && make build && rm -rf NBTEditor.app && mv build/bin/NBTEditor.app . && open NBTEditor.app