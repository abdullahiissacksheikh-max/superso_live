#include <vpx/vpx_decoder.h>
#include "PeerVP8.h"
#include <stdlib.h>
#include <string.h>
#include <vpx/vp8cx.h>
#include <vpx/vp8dx.h>

struct PeerVP8 {
    vpx_codec_ctx_t encoder, decoder;
    unsigned width, height;
    int64_t frame;
};

PeerVP8 *peer_vp8_create(unsigned width, unsigned height) {
    if (width < 16 || width > 1920 || height < 16 || height > 1080 ||
        width % 2 || height % 2) return NULL;
    PeerVP8 *codec = calloc(1, sizeof(*codec));
    if (!codec) return NULL;
    codec->width = width;
    codec->height = height;
    vpx_codec_enc_cfg_t config;
    if (vpx_codec_enc_config_default(vpx_codec_vp8_cx(), &config, 0)) goto fail;
    config.g_w = width;
    config.g_h = height;
    config.g_timebase.num = 1;
    config.g_timebase.den = 30;
    config.g_lag_in_frames = 0;
    config.rc_dropframe_thresh = 0;
    config.rc_resize_allowed = 0;
    config.kf_max_dist = 60;
    if (vpx_codec_enc_init(&codec->encoder, vpx_codec_vp8_cx(), &config, 0)) goto fail;
    if (vpx_codec_dec_init(&codec->decoder, vpx_codec_vp8_dx(), NULL, 0)) {
        vpx_codec_destroy(&codec->encoder);
        goto fail;
    }
    return codec;
fail:
    free(codec);
    return NULL;
}

void peer_vp8_destroy(PeerVP8 *codec) {
    if (!codec) return;
    vpx_codec_destroy(&codec->encoder);
    vpx_codec_destroy(&codec->decoder);
    free(codec);
}

const uint8_t *peer_vp8_encode(PeerVP8 *codec, const uint8_t *i420,
                              size_t count, size_t *written) {
    if (!codec || !i420 || !written ||
        count != codec->width * codec->height * 3 / 2) return NULL;
    vpx_image_t image;
    if (!vpx_img_wrap(&image, VPX_IMG_FMT_I420, codec->width, codec->height, 1,
                      (unsigned char *)i420)) return NULL;
    if (vpx_codec_encode(&codec->encoder, &image, codec->frame++, 1, 0, VPX_DL_REALTIME))
        return NULL;
    vpx_codec_iter_t iter = NULL;
    const vpx_codec_cx_pkt_t *packet;
    while ((packet = vpx_codec_get_cx_data(&codec->encoder, &iter))) {
        if (packet->kind != VPX_CODEC_CX_FRAME_PKT) continue;
        if (packet->data.frame.flags & (VPX_FRAME_IS_FRAGMENT | VPX_FRAME_IS_INVISIBLE)) return NULL;
        *written = packet->data.frame.sz;
        return packet->data.frame.buf;
    }
    return NULL;
}

int peer_vp8_decode(PeerVP8 *codec, const uint8_t *input, size_t count,
                    uint8_t *i420, size_t capacity) {
    if (!codec || !input || !i420 || count < 3 || count > 4194272 ||
        capacity != codec->width * codec->height * 3 / 2) return 0;
    if (!(input[0] & 1)) {
        vpx_codec_stream_info_t info = { .sz = sizeof(info) };
        if (vpx_codec_peek_stream_info(vpx_codec_vp8_dx(), input, (unsigned)count, &info) ||
            info.w != codec->width || info.h != codec->height) return 0;
    }
    if (vpx_codec_decode(&codec->decoder, input, (unsigned)count, NULL, 0)) return 0;
    vpx_codec_iter_t iter = NULL;
    vpx_image_t *image = vpx_codec_get_frame(&codec->decoder, &iter);
    if (!image || image->d_w != codec->width || image->d_h != codec->height ||
        image->fmt != VPX_IMG_FMT_I420) return 0;
    for (int plane = 0; plane < 3; plane++) {
        const size_t width = image->d_w >> (plane != 0);
        const size_t height = image->d_h >> (plane != 0);
        if (image->stride[plane] < (int)width || !image->planes[plane]) return 0;
        for (size_t y = 0; y < height; y++) {
            memcpy(i420, image->planes[plane] + y * image->stride[plane], width);
            i420 += width;
        }
    }
    return 1;
}
