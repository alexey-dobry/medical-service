#!/bin/sh
set -eu

BOOTSTRAP="${BOOTSTRAP:-kafka:9092}"

grep -v '^[[:space:]]*#' /init/topics.txt | while read -r topic partitions; do
  [ -n "$topic" ] || continue
  /opt/kafka/bin/kafka-topics.sh --bootstrap-server "$BOOTSTRAP" \
    --create --if-not-exists \
    --topic "$topic" --partitions "${partitions:-1}" --replication-factor 1
done

/opt/kafka/bin/kafka-topics.sh --bootstrap-server "$BOOTSTRAP" --list