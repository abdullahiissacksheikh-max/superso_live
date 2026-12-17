#ifndef SUPERSO_PEER_VP8_H
#define SUPERSO_PEER_VP8_H
#include <stddef.h>
#include <stdint.h>

typedef struct PeerVP8 PeerVP8;
PeerVP8 *peer_vp8_create(unsigned width, unsigned height);
void peer_vp8_destroy(PeerVP8 *codec);

// Buffers returned by the encoder are valid only until the next call.
const uint8_t *peer_vp8_encode(PeerVP8 *codec, const uint8_t *i420,
                              size_t count, size_t *written);
int peer_vp8_decode(PeerVP8 *codec, const uint8_t *input, size_t count,
                    uint8_t *i420, size_t capacity);
#endif
