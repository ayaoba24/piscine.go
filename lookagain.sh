#!/bin/bash
find . -type f -name "*.sh" | xargs -n1 basename | sed 's/\.sh$//' | sort -r

