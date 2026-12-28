#!/bin/sh
# Starts the Docker VM the scrapers run in. Unknown code runs there, so:
# - no Mac folder is shared (Colima shares the home folder, writable, by default)
# - containers reach the internet, never the local network or the VM itself.
set -e
P=does-it-scrape
colima status --profile $P >/dev/null 2>&1 ||
  colima start --profile $P --mount none --cpus 4 --memory 4 --disk 20 --ssh-config=false --activate=false
# iptables rules are lost when the VM stops, so they are applied on every start.
colima ssh --profile $P -- sudo sh <<'RULES'
set -e
rule() { iptables -C "$@" 2>/dev/null || iptables -I "$@"; }
for net in 10.0.0.0/8 172.16.0.0/12 192.168.0.0/16 169.254.0.0/16 100.64.0.0/10; do
  rule DOCKER-USER -i docker0 -d $net -j DROP
done
rule INPUT -i docker0 -j DROP
for proto in udp tcp; do
  rule INPUT -i docker0 -p $proto --dport 53 -j ACCEPT # the VM's own resolver, inserted above the DROP
done
RULES
