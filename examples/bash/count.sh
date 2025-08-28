#!/bin/bash

# Resolve parameters passed to the script
# $1 for count number
# $2 for sleep duration

for ((COUNT = 1; COUNT <= $1; COUNT++)); do
	echo "$COUNT"
	sleep "$2"
done
