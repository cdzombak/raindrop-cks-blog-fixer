# Raindrop CKS Blog Fixer

This program helps maintain your Raindrop.io bookmarks of pages from [Chris Siebenmann's blog/wiki](https://utcc.utoronto.ca/~cks/space/). It fetches each page's HTML, extracts the title, and updates the Raindrop bookmark title to `Chris's Wiki :: <extracted title>`. It also removes the `via:IFTTT` tag and adds `via:cks-blog-fixer` to mark processed bookmarks.

## Usage

```bash
# Run in dry-run mode (default; no changes will be made in Raindrop):
RAINDROP_TOKEN=your-token-here go run .

# Run in non-dry-run mode to actually make changes in Raindrop:
RAINDROP_TOKEN=your-token-here go run . -dry-run=false
```

### Flags

- `-dry-run` (default `true`): Don't make any changes to Raindrop.
- `-verbose`: Print verbose information.
- `-version`: Print version and exit.

### Environment Variables

- `RAINDROP_TOKEN` (required): Your Raindrop.io API token.

## Author & LICENSE

- Chris Dzombak
- This is a private repo; internal use only.
