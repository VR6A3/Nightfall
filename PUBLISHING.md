# Publishing the project website

The website is in the repository root and can be served by GitHub Pages.

Repository owner setup: Settings → Pages → Build and deployment → Deploy from a branch → main → / (root) → Save. When the deployment succeeds, verify all five gallery tabs and links on the published site. Add the Pages URL to the repository About website field.

For the GitHub repository social preview, open Settings → General → Social preview and upload `assets/social-preview.jpg`. The website already refers to this image in its Open Graph metadata.

For every release, verify the release has a Windows ZIP asset, publish the corresponding checksum, and keep the version-specific verification instructions accurate. The main download buttons always point to the latest release page, avoiding a dependency on a fixed ZIP filename.
