# Publishing the project website

The website is in the repository root and can be served by GitHub Pages.

Repository owner setup: Settings → Pages → Build and deployment → Deploy from a branch → main → / (root) → Save. When the deployment succeeds, verify all five gallery tabs and links on the published site. Add the Pages URL to the repository About website field.

The GitHub social preview uses `assets/social.jpg`. When replacing it, also upload the new image under Settings → General → Social preview.

For every release, verify the release has a Windows ZIP asset, publish the corresponding checksum, and keep the version-specific verification instructions accurate. Update both direct ZIP links, version, size and verification command in README.md. Keep the release notes link pointed at the latest release.
