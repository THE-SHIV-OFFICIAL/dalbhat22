# Thumbnail rules
- Resolve YouTube artwork from the current song URL or YouTube track ID before considering a supplied cover URL, so bot branding cannot replace song artwork.
- Keep thumbnail generation in internal/thumb and URL resolution in internal/utils, so play, autoplay, and MORE share the same cover logic without import cycles.
