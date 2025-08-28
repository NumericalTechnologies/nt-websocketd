#!/bin/bash

while read -r line; do
	echo "$line"

	echo "$(date)" "(1 line(s) received)" >&2

done < <(cat /dev/stdin)
