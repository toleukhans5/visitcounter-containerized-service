#!/usr/bin/env bash
# Қарапайым жүктеме: N сұраныс. Дашбордтағы өзгерісті көру үшін.
N="${1:-500}"
for i in $(seq "$N"); do curl -s -o /dev/null localhost:8088/ & [ $((i%20)) -eq 0 ] && wait; done; wait
echo "$N сұраныс жіберілді"
