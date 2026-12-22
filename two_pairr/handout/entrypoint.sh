#!/bin/sh
set -e
socat -v -T 90 TCP-LISTEN:1001,fork,reuseaddr,bind=0.0.0.0 EXEC:"python3 /home/ctf/chall/main.py" &
socat -v -T 90 TCP-LISTEN:1002,fork,reuseaddr,bind=0.0.0.0 EXEC:"python3 /home/ctf/poker_core/main.py" &
wait