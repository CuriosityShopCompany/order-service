#!/bin/sh
set -eu
for topic in "$KAFKA_ORDER_TOPIC" "$KAFKA_LOGISTICS_TOPIC" \
             "$KAFKA_PICKUP_TOPIC"; do
  /opt/kafka/bin/kafka-topics.sh \
    --bootstrap-server kafka:9092 --create --if-not-exists \
    --topic "$topic" --partitions "$KAFKA_TOPIC_PARTITIONS" \
    --replication-factor 1
 done
/opt/kafka/bin/kafka-topics.sh --bootstrap-server kafka:9092 --list
