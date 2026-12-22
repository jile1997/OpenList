# Frontend source companion

The backend and frontend are separate upstream repositories. `task-list-refresh.patch` preserves both frontend commits in this backend deployment branch, without putting frontend application files into the backend source tree.

- Upstream: https://github.com/OpenListTeam/OpenList-Frontend
- Base: v4.2.5, `cbc6c2a5ac70bb1cb4b131423b0f27b760d1400a`
- Tested frontend: `923acb372da95cc8bd449a5f3c2cf908d412b9cc`
- Changes: poll completed task panels, browser regression fixture, versioned frontend archive builder, and mobile navigation in the fixture.

To reconstruct source, clone the frontend at v4.2.5 into a new checkout, create a local branch, and run `git am /absolute/path/to/task-list-refresh.patch`. The resulting source tree matches the tested frontend; commit IDs can differ because the committer timestamp changes. Use its `scripts/build-task-refresh.sh` to package it. The backend builder records the actual reconstructed frontend revision and checksum.

The existing verified image is built from backend `d34857b3be98eef35a0a2670ed08d37a46e1c250` and frontend `923acb372da95cc8bd449a5f3c2cf908d412b9cc`. Adding these source-backup files does not change that already built image. Image verification and hashes are in its local release directory.

This deployment branch targets the installed v4.2.5 and does not introduce a database/configuration migration or change API request/response schemas. Production 115 acceptance is still pending on host 192.168.50.240.

As checked on 2026-12-22, upstream's latest stable release is v4.2.10. This patch has not been built or tested on that release or current main. Direct patch application detects context differences in both 115 clients (upstream already changed the error formatting). A future upstream contribution should be adapted to the current main and tested there, separately from this v4.2.5 deployment image. Backend and frontend contributions belong to their respective upstream repositories.
