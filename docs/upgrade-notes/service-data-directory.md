- **Linux, if you gave the trellisd service a `TRELLIS_DATA_DIR` of its own:** the service no longer starts with another data directory than `/var/lib/trellis`, because an update would copy and restore the wrong one. The installation says so, and changes nothing in your directory. Your surveys stay where they are. To go on using them:
  1. Stop the service: `sudo systemctl stop trellisd`.
  2. Make your directory appear at `/var/lib/trellis`: mount its disk there, or bind the directory with `sudo mount --bind /your/directory /var/lib/trellis`. For a bind, add the line `/your/directory /var/lib/trellis none bind 0 0` to `/etc/fstab`, so that it is there after a restart too.
  3. Remove the `TRELLIS_DATA_DIR` line you added with `sudo systemctl edit trellisd`.
  4. Start the service: `sudo systemctl start trellisd`.

  **Automatic updates fail until you have done this.** The service goes back to the release before and keeps running on your directory. Then the next scheduled run closes the failed update, and the one after it installs this release.
