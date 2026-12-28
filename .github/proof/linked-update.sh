#!/bin/bash
# A real update and a rollback with the data folder behind a link of root's.
set -u
bad=0
say() { echo "== $*"; }
check() { if "${@:2}"; then echo "ok: $1"; else echo "BAD: $1"; bad=1; fi; }
up() {
  for _ in $(seq 60); do
    v=$(curl -sk --max-time 2 https://127.0.0.1:8446/__version) && [ -n "$v" ] && { echo "$v" | cut -c1-200; return 0; }
    sleep 1
  done
  journalctl -u trellisd -o cat | tail -30
  return 1
}
runs() { curl -sk --max-time 5 https://127.0.0.1:8446/__version | grep -q "\"$1\""; }
others() { [ -z "$(find /srv/surveys ! -user trellis)" ] || { find /srv/surveys ! -user trellis -ls; return 1; }; }
link() { [ -L /var/lib/trellis ] && [ "$(readlink /var/lib/trellis)" = /srv/surveys ] && [ "$(stat -c %U /var/lib/trellis)" = root ]; }
kept() { sha256sum /srv/surveys/auth /srv/surveys/auth/* /srv/surveys/marker.txt 2>/dev/null; }
beside() { find /srv /var/lib -maxdepth 1 -iname '*trellis*' -printf '%p %u %m %y\n' | sort; }

say install; dpkg -i /tmp/pkg/trellisd_98.0.0_amd64.deb >/root/dpkg 2>&1 || exit 1; dpkg -i /tmp/pkg/proof-tool.deb; up || exit 1
systemctl stop trellisd trellisd-update.path trellisd-update.timer trellisd-update-boot.timer
beside; mv /var/lib/trellis /srv/surveys; ln -s /srv/surveys /var/lib/trellis
trellisd setup --username surveyor --updates off --generate-password >/root/pw 2>/root/err; check "setup" [ $? = 0 ]
echo before | sudo -u trellis tee /srv/surveys/marker.txt >/dev/null
systemctl start trellisd; up || exit 1
kept >/root/before; wc -l </root/before; ls -la /srv/surveys; beside

say update
PROOF_STEP=install PROOF_RUNNING=98.0.0 PROOF_PACKAGES=/tmp/pkg /opt/proof/trellisd.test -test.v -test.run '^TestProofUpdate$'; check "the update" [ $? = 0 ]
up; check "99.0.0 runs" runs 99.0.0; check "the link is as before" link; check "all files are the service's" others
kept | diff /root/before - ; check "accounts and data are as before" [ $? = 0 ]
beside; trellisd update --unfinished; check "nothing is unfinished" [ $? = 0 ]
systemctl stop trellisd; trellisd backup -o /root/after.tgz; check "a backup with the new release" [ $? = 0 ]
systemctl start trellisd; up

say rollback
echo newer | sudo -u trellis tee /srv/surveys/marker.txt >/dev/null
PROOF_STEP=rollback PROOF_RUNNING=99.0.0 PROOF_PACKAGES=/tmp/pkg /opt/proof/trellisd.test -test.v -test.run '^TestProofUpdate$'; check "the rollback" [ $? = 0 ]
up; check "98.0.0 runs" runs 98.0.0; check "the link is as before" link; check "all files are the service's" others
check "the data from before the update" grep -qx before /srv/surveys/marker.txt
beside; trellisd update --unfinished; check "nothing is unfinished" [ $? = 0 ]
exit $bad
