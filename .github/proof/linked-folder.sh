#!/bin/bash
set -u
install -m755 /tmp/in/trellisd /usr/bin/trellisd; cp /tmp/in/*.service /tmp/in/*.path /tmp/in/*.timer /usr/lib/systemd/system/
groupadd --system trellis; useradd --system --gid trellis --home-dir /var/lib/trellis --no-create-home --shell /usr/sbin/nologin trellis
mkdir -m 700 /srv/surveys; chown trellis:trellis /srv/surveys; ln -s /srv/surveys /var/lib/trellis
systemctl daemon-reload
say() { echo "== $*"; }
up() { for _ in $(seq 40); do journalctl -u trellisd --since "$since" -o cat | grep -q 'trellisd listening' && { echo "listening"; return; }; sleep .5; done; echo "NOT UP"; journalctl -u trellisd -o cat | tail -20; exit 1; }
start() { since=$(date '+%F %T'); sleep 1; systemctl start trellisd; up; }
others() { find /srv/surveys ! -user trellis | head; }
say service; start; ls /srv/surveys; echo "not the service's: $(others | wc -l)"; [ -L /var/lib/trellis ] && echo "link stays"
say "backup while it runs"; trellisd backup -o /root/x.tgz 2>&1 | tail -1
systemctl stop trellisd
say setup; trellisd setup --username surveyor --updates off --generate-password >/root/pw 2>/root/err; echo "exit $?"; cut -c1-200 /root/err; echo "not the service's: $(others | wc -l)"
say backup; trellisd backup -o /root/b.tgz; echo "exit $?"
say restore; trellisd restore /root/b.tgz | head -3; echo "exit ${PIPESTATUS[0]}"; echo "not the service's: $(others | wc -l)"
say "support bundle"; trellisd support-bundle -o /root/s.tgz | cut -c1-200 | tail -2; echo "exit ${PIPESTATUS[0]}"
say "service again"; start
for a in "--settle" "--unfinished" "--mode check"; do say "update $a"; trellisd update $a 2>&1 | cut -c1-300 | tail -2; echo "exit ${PIPESTATUS[0]}"; done
say "setup link"; trellisd setup link >/root/l 2>&1; echo "exit $?"
say "update from an empty folder"; mkdir /srv/rel; trellisd update --source /srv/rel 2>&1 | cut -c1-300 | tail -2
systemctl stop trellisd
for d in /var/lib/trellis /var/lib/trellis/ /var/lib/trellis/. /srv/surveys; do
  say "named $d"; TRELLIS_DATA_DIR=$d trellisd restore /root/b.tgz >/dev/null 2>/root/r; echo "exit $?"; cut -c1-300 /root/r; echo "not the service's: $(others | wc -l)"
done
say "the service's own link"; systemctl stop trellisd; chown -h trellis /var/lib/trellis; since=$(date '+%F %T'); sleep 1; systemctl start trellisd; sleep 4; journalctl -u trellisd --since "$since" -o cat | grep -iE 'refus|link' | head -2 | cut -c1-400; systemctl is-active trellisd
trellisd backup -o /root/n.tgz 2>&1 | cut -c1-300; ls /root/n.tgz 2>&1
trellisd restore /root/b.tgz 2>&1 | cut -c1-300
trellisd update --settle 2>&1 | cut -c1-300; echo "exit ${PIPESTATUS[0]}"
