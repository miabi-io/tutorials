# Deploy from Git: no Dockerfile, no CI

A one-page Node.js site with no Dockerfile. Point a Miabi app at this repository with **Source path**
`deploy-from-git`, leave **Build method** on Auto, and Miabi builds it with Cloud Native Buildpacks on a
runner, then deploys it. The page shows the branch, commit and release Miabi set for it.

```bash
miabi apps create git-web --git-repo https://github.com/miabi-io/tutorials.git --path deploy-from-git
```

It listens on `MIABI_PORT` (8080 by default). Docs: [Deploy from Git](https://docs.miabi.io/docs/applications/deploy-from-git).
