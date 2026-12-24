# CI/CD Pipelines: secrets, scans and nightly builds

A small Go app and the Miabi pipeline that tests, signs, builds, scans and deploys it. The page shows the
version, commit and run that shipped it, and whether the build info was signed with the app's own key.

| File | What it is |
|---|---|
| [`pipeline.yaml`](pipeline.yaml) | The app's pipeline, as the video starts it: an old Alpine base, and a scan that only reports |
| [`sign.sh`](sign.sh) | Writes `build.json`, signed with `SIGNING_KEY` |
| [`base/`](base) | A shared base image and its pipeline, bound to the repository: it builds and pushes, and deploys nothing |

To try it: create an app from this repository, with `SIGNING_KEY` set to `${{ secrets.pipe-signing-key }}`. Create that
secret, then a pipeline in the console with the app as its source and `pipeline.yaml` as its spec, and choose **Run now**.

The scan finds high and critical vulnerabilities in `alpine:3.20.0` on purpose. Remove `continue-on-error` to let it stop the
deploy, and set `RUNTIME` to `gcr.io/distroless/static-debian12:nonroot` to fix it.

Docs: [Pipelines](https://docs.miabi.io/cicd/pipelines).
