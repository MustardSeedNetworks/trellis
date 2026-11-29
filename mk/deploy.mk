# Deployment validation: the check that runs AFTER an install. Packages are
# built by goreleaser in CI, so there is no local deb/rpm target to duplicate
# that path; what the build contract needs locally is the assertion that the
# daemon answering is the release that was installed.
#
#   make deploy-validate EXPECT=v0.12.44 CAFILE=<data dir>/certs/server.crt
#   make deploy-validate EXPECT=v0.12.44 URL=https://<hostname>:8446 CAFILE=server.crt
#
# EXPECT, not VERSION: the Makefile owns VERSION as this working tree's
# `git describe`, which is not a release. URL defaults to the loopback port
# trellisd serves HTTPS on; CAFILE is the daemon's self-signed certificate,
# which is its own CA.

.PHONY: deploy-validate

deploy-validate:
ifndef EXPECT
	$(error EXPECT is required, e.g. make deploy-validate EXPECT=v0.12.44)
endif
	@./scripts/deploy-validate.py --expect "$(EXPECT)" $(if $(URL),--url "$(URL)") $(if $(CAFILE),--cafile "$(CAFILE)")
