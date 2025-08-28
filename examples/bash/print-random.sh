#!/bin/bash

# Print random characters
# $1 for number of lines
# $2 for length of random characters

var="abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

for ((i = 1; i <= $1; i++)); do
	for ((j = 1; j <= $2; j++)); do
		echo -n "${var:$((RANDOM % ${#var})):1}"
	done
	echo ""
done
