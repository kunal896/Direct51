# Publish Direct 5.1 on GitHub

1. Create a repository named `direct51` (or a name you prefer).
2. Extract the source ZIP. Add its contents, including hidden `.gitignore`,
   to the root of your repository. Check README.md, LICENSE and all source
   files are at the root or in the relevant subdirectories. Review the chosen
   MIT license before publishing.
3. Commit the files (suggested message: `Release Direct 5.1 audio-only LAN streaming`).
4. Open your repository, select **Releases**, then **Create a new release**.
5. Create tag `v1.1.1` against the source commit. Set title
   `Direct 5.1 v1.1.1 — Windows + Android TV`.
6. Copy the contents of RELEASE-NOTES.md into the description. Extract the
   release-assets ZIP supplied separately and attach these three files
   individually:
   - Direct51-v1.1.1-windows-x64.zip
   - Direct51-v1.1.apk
   - SHA256SUMS.txt
7. Review and publish. GitHub generates its own source-code archives for the
   tag. Do not upload the outer release-assets wrapper or the private
   signing backup.

Never commit APK signing keys, keystores, pairing codes, IP addresses from
your setup, ADB keys, local saved configurations or unrelated personal test
media. Keep the existing private APK signing backup secure: it is needed
to sign compatible future APK updates. The release binaries already
contain the generated audio fixtures; users need no extra test media.

For verifying release downloads on Windows:

```powershell
Get-FileHash .\Direct51-v1.1.apk -Algorithm SHA256
Get-FileHash .\Direct51-v1.1.1-windows-x64.zip -Algorithm SHA256
```

Compare the results with SHA256SUMS.txt.
