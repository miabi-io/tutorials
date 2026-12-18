# Sealed secrets

The guestbook, deployed with GitOps, with its admin token kept in Git as a SealedSecret.

- `app.yaml`: the app; `ADMIN_TOKEN` reads the secret `seal-admin-token`, and its SQLite database lives on `/data`.
- `volume.yaml`: the volume `seal-data` mounted there.
- `secrets.yaml`: the secret. It starts as a plain-text `Secret`, which a GitOps source with
  **Sealed secrets only** refuses, and is sealed on camera with
  `miabi secrets seal -f secrets.yaml --in-place --public-key-file .miabi/sealing.pub`.

See [Sealed secrets](https://docs.miabi.io/docs/secrets/sealed-secrets).
