# 115 offline status hotfix

Base: upstream v4.2.5, commit `cc87e88f038a5a27c8782afc7b66a3c1a3cdcb77`.
Related upstream report: https://github.com/OpenListTeam/OpenList/issues/2954.

## Behavior

- Both 115 Cloud and 115 Open return a non-null waiting status while a new task becomes visible (up to one minute). A missing task after the grace period reports an unknown outcome, never successful completion or confirmed deletion.
- A whole-run retry reuses an accepted 115 task identifier instead of calling AddURL again. Other offline tools retain their existing submission behavior.
- Empty statuses from any tool are bounded query errors instead of nil-pointer panics.
- This does not fix the separate fractional progress decoding issue in 115 Open's SDK. The identifier survives retries within the running process; its persistence format is unchanged, so this is not a guarantee against re-addition after process restart.
- OpenList's existing 115 task cleanup behavior is unchanged. Directory-cache refresh is a separate concern.

## Build and validation

Run `bash deploy/115-status-fix/build.sh` from a committed checkout. It builds a source snapshot with the checksummed official v4.2.5 frontend, pinned Go builder and official v4.2.5 runtime. The output is currently **linux/amd64**. It does not publish the image or contact 115.

Focused tests cover missing task synchronization, grace-period expiry, nil-status recovery, and 115 Cloud/Open retries submitting exactly once. Run Go tests with `-tags=jsoniter` for `./internal/offline_download/tool`, `./internal/offline_download/115`, and `./internal/offline_download/115_open`. Docker build caches are under the invoking user's cache directory.

## Deployment and rollback

Inspect the target's architecture, image digest, Compose configuration, ports, user, environment and persistent mounts before replacing anything. Do not print or commit secret settings. Confirm offline and other mutating tasks are idle before restarting; stopping a running offline task can trigger upstream cancellation behavior.

Retain the old image locally. With the service stopped, back up its complete data directory (including SQLite database, WAL/SHM if present, configuration and task files), then change only the image reference in the existing deployment configuration. Preserve its existing mounts and all other settings. Start it and verify the patched version, frontend, login, directory reads and logs without submitting real offline tasks.

On failure stop the new instance and restore the previous image/configuration; restore the stopped data snapshot if startup changed it. Never run the old and new containers against the same writable data directory at once. Do not copy production credentials into the isolated smoke instance. Remote activation requires access to the existing host's deployment manager.
