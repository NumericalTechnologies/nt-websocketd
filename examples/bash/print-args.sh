#!/bin/bash

# Print all arguments passed to the script
for ARG in "$@"; do
	echo ARG_"$ARG"
done

# Print all ENV variables
for VAR in $(env); do
	echo ENV_"$VAR"
done

# Echo
while read -r line; do
	echo "$line"

	echo "$(date)" "(1 line(s) received)" >&2

done < <(cat /dev/stdin)
