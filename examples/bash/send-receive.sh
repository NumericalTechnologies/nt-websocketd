#!/bin/bash

while getopts s: flag; do
	case "$flag" in
	s) sid=${OPTARG} ;;
	*) ;;
	esac
done

while true; do
	cnt=0
	while read -t 0.01 _; do
		((cnt++))
	done

	echo "$(date)" "($cnt line(s) received for sid $sid)"
	sleep $((RANDOM % 10 + 1)) &
	wait
done
