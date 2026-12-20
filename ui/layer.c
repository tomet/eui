
#include <wayland-client.h>
#include <stdint.h>
#include <string.h>

#include "wlr-layer-shell-client-protocol.h"
#include "xdg-shell-client-protocol.h"

enum panel_position {
    PANEL_TOP,
    PANEL_BOTTOM,
    PANEL_LEFT,
    PANEL_RIGHT
};

static struct wl_display *display;
static struct wl_surface *surface;

static struct wl_registry *registry;
static struct zwlr_layer_shell_v1 *layer_shell;
static struct zwlr_layer_surface_v1 *layer_surface;

static int configure_pending;
static int has_configured;
static int closed;

static int configured_width;
static int configured_height;


// ------------------------------------------------------------
// Layer-Shell Events
// ------------------------------------------------------------

static void layer_configure(
    void *data,
    struct zwlr_layer_surface_v1 *layer,
    uint32_t serial,
    uint32_t width,
    uint32_t height)
{
    zwlr_layer_surface_v1_ack_configure(layer, serial);

    configured_width = width;
    configured_height = height;

    configure_pending = 1;
    has_configured = 1;
}


static void layer_closed(
    void *data,
    struct zwlr_layer_surface_v1 *layer)
{
    closed = 1;
}


static const struct zwlr_layer_surface_v1_listener layer_listener = {
    .configure = layer_configure,
    .closed = layer_closed,
};


// ------------------------------------------------------------
// Wayland Registry
// ------------------------------------------------------------

static void registry_global(
    void *data,
    struct wl_registry *registry,
    uint32_t name,
    const char *interface,
    uint32_t version)
{
    if (strcmp(interface, zwlr_layer_shell_v1_interface.name) == 0) {
        uint32_t v = version < 4 ? version : 4;

        layer_shell = wl_registry_bind(
            registry,
            name,
            &zwlr_layer_shell_v1_interface,
            v
        );
    }
}


static void registry_global_remove(
    void *data,
    struct wl_registry *registry,
    uint32_t name)
{
}


static const struct wl_registry_listener registry_listener = {
    .global = registry_global,
    .global_remove = registry_global_remove,
};


// ------------------------------------------------------------
// Layer-Shell Initialization
// ------------------------------------------------------------

int layer_init(
    void *wl_display_ptr,
    void *wl_surface_ptr,
    int position,
    int thickness)
{
    if (thickness <= 0)
        return -1;

    uint32_t anchor;
    uint32_t width = 0;
    uint32_t height = 0;

    switch (position) {

    case PANEL_TOP:
        anchor =
            ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_RIGHT;

        height = thickness;
        break;

    case PANEL_BOTTOM:
        anchor =
            ZWLR_LAYER_SURFACE_V1_ANCHOR_BOTTOM |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_RIGHT;

        height = thickness;
        break;

    case PANEL_LEFT:
        anchor =
            ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_BOTTOM;

        width = thickness;
        break;

    case PANEL_RIGHT:
        anchor =
            ZWLR_LAYER_SURFACE_V1_ANCHOR_RIGHT |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP |
            ZWLR_LAYER_SURFACE_V1_ANCHOR_BOTTOM;

        width = thickness;
        break;

    default:
        return -2;
    }

    display = wl_display_ptr;
    surface = wl_surface_ptr;

    registry = wl_display_get_registry(display);
    if (!registry)
        return -3;

    wl_registry_add_listener(
        registry,
        &registry_listener,
        NULL
    );

    // Initiale Registry-Ereignisse abholen.
    if (wl_display_roundtrip(display) < 0)
        return -4;

    if (!layer_shell)
        return -5;

    layer_surface = zwlr_layer_shell_v1_get_layer_surface(
        layer_shell,
        surface,
        NULL,
        ZWLR_LAYER_SHELL_V1_LAYER_TOP,
        "eui-panel"
    );

    if (!layer_surface)
        return -6;

    zwlr_layer_surface_v1_add_listener(
        layer_surface,
        &layer_listener,
        NULL
    );

    // Größe und Position konfigurieren.
    zwlr_layer_surface_v1_set_size(
        layer_surface,
        width,
        height
    );

    zwlr_layer_surface_v1_set_anchor(
        layer_surface,
        anchor
    );

    // Platz für das Panel reservieren.
    zwlr_layer_surface_v1_set_exclusive_zone(
        layer_surface,
        thickness
    );

    zwlr_layer_surface_v1_set_keyboard_interactivity(
        layer_surface,
        ZWLR_LAYER_SURFACE_V1_KEYBOARD_INTERACTIVITY_NONE
    );

    // Erste Surface-Commit ohne Buffer.
    wl_surface_commit(surface);

    return wl_display_flush(display) < 0 ? -7 : 0;
}


// ------------------------------------------------------------
// Configuration
// ------------------------------------------------------------

int layer_take_configure(int *width, int *height)
{
    if (!configure_pending)
        return 0;

    configure_pending = 0;

    *width = configured_width;
    *height = configured_height;

    return 1;
}


int layer_is_configured(void)
{
    return has_configured;
}


int layer_is_closed(void)
{
    return closed;
}


// ------------------------------------------------------------
// Cleanup
// ------------------------------------------------------------

void layer_destroy(void)
{
    if (layer_surface) {
        zwlr_layer_surface_v1_destroy(layer_surface);
        layer_surface = NULL;
    }

    if (layer_shell) {
        zwlr_layer_shell_v1_destroy(layer_shell);
        layer_shell = NULL;
    }

    if (registry) {
        wl_registry_destroy(registry);
        registry = NULL;
    }

    wl_display_flush(display);

    display = NULL;
    surface = NULL;
}

