#!/bin/sh
# rpm only: starts trellisd.service after the whole transaction, so an
# upgrade's old %preun cannot stop what postinstall started.
/usr/share/trellis/start-service.sh
exit 0
