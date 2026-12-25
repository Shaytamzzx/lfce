package main

import "strings"

// set builds a lookup set from a list of names.
func set(keys ...string) map[string]bool {
	m := make(map[string]bool, len(keys))
	for _, k := range keys {
		m[k] = true
	}
	return m
}

// hyprlandSections maps a Hyprland section (dot-joined for nested
// sections) to the keys that are valid inside it.
var hyprlandSections = map[string]map[string]bool{
	"general": set(
		"border_size", "no_border_on_floating", "gaps_in", "gaps_out",
		"gaps_workspaces", "float_gaps", "col.inactive_border",
		"col.active_border", "col.nogroup_border",
		"col.nogroup_border_active", "layout", "no_focus_fallback",
		"resize_on_border", "extend_border_grab_area",
		"hover_icon_on_border", "allow_tearing", "resize_corner",
		"locale", "modal_parent_blocking",
	),
	"general.snap": set(
		"enabled", "window_gap", "monitor_gap", "border_overlap",
	),
	"decoration": set(
		"rounding", "rounding_power", "active_opacity",
		"inactive_opacity", "fullscreen_opacity", "dim_inactive",
		"dim_strength", "dim_special", "dim_around", "screen_shader",
		"border_part_of_window",
	),
	"decoration.blur": set(
		"enabled", "size", "passes", "ignore_opacity",
		"new_optimizations", "xray", "noise", "contrast", "brightness",
		"vibrancy", "vibrancy_darkness", "special", "popups",
		"popups_ignorealpha", "input_methods",
		"input_methods_ignorealpha",
	),
	"decoration.shadow": set(
		"enabled", "range", "render_power", "sharp", "ignore_window",
		"color", "color_inactive", "offset", "scale",
	),
	"animations": set(
		"enabled", "first_launch_animation", "bezier", "animation",
	),
	"input": set(
		"kb_model", "kb_layout", "kb_variant", "kb_options", "kb_rules",
		"kb_file", "numlock_by_default", "resolve_binds_by_sym",
		"repeat_rate", "repeat_delay", "sensitivity", "accel_profile",
		"force_no_accel", "left_handed", "scroll_points",
		"scroll_method", "scroll_button", "scroll_button_lock",
		"scroll_factor", "natural_scroll", "follow_mouse",
		"follow_mouse_threshold", "focus_on_close", "mouse_refocus",
		"float_switch_override_focus", "special_fallthrough",
		"off_window_axis_events", "emulate_discrete_scroll",
	),
	"input.touchpad": set(
		"disable_while_typing", "natural_scroll", "scroll_factor",
		"middle_button_emulation", "tap_button_map",
		"clickfinger_behavior", "tap-to-click", "drag_lock",
		"tap-and-drag", "flip_x", "flip_y",
	),
	"input.touchdevice": set(
		"transform", "output", "enabled",
	),
	"input.tablet": set(
		"transform", "output", "region_position",
		"absolute_region_position", "region_size", "relative_input",
		"left_handed", "active_area_size", "active_area_position",
	),
	"gestures": set(
		"workspace_swipe", "workspace_swipe_fingers",
		"workspace_swipe_min_fingers", "workspace_swipe_distance",
		"workspace_swipe_touch", "workspace_swipe_invert",
		"workspace_swipe_touch_invert",
		"workspace_swipe_min_speed_to_force",
		"workspace_swipe_cancel_ratio", "workspace_swipe_create_new",
		"workspace_swipe_direction_lock",
		"workspace_swipe_direction_lock_threshold",
		"workspace_swipe_forever", "workspace_swipe_use_r",
	),
	"group": set(
		"auto_group", "insert_after_current", "focus_removed_window",
		"drag_into_group", "merge_groups_on_drag",
		"merge_groups_on_groupbar",
		"merge_floated_into_tiled_on_groupbar",
		"group_on_movetoworkspace", "col.border_active",
		"col.border_inactive", "col.border_locked_active",
		"col.border_locked_inactive",
	),
	"group.groupbar": set(
		"enabled", "font_family", "font_size", "font_weight_active",
		"font_weight_inactive", "gradients", "height", "indicator_gap",
		"indicator_height", "stacked", "priority", "render_titles",
		"text_offset", "scrolling", "rounding", "gradient_rounding",
		"round_only_edges", "gradient_round_only_edges", "text_color",
		"col.active", "col.inactive", "col.locked_active",
		"col.locked_inactive", "gaps_in", "gaps_out", "keep_upper_gap",
	),
	"misc": set(
		"disable_hyprland_logo", "disable_splash_rendering",
		"col.splash", "font_family", "splash_font_family",
		"force_default_wallpaper", "vfr", "vrr",
		"mouse_move_enables_dpms", "key_press_enables_dpms",
		"always_follow_on_dnd", "layers_hog_keyboard_focus",
		"animate_manual_resizes", "animate_mouse_windowdragging",
		"disable_autoreload", "enable_swallow", "swallow_regex",
		"swallow_exception_regex", "focus_on_activate",
		"mouse_move_focuses_monitor", "render_ahead_of_time",
		"render_ahead_safezone", "allow_session_lock_restore",
		"session_lock_xray", "background_color",
		"close_special_on_empty", "new_window_takes_over_fullscreen",
		"on_focus_under_fullscreen", "exit_window_retains_fullscreen",
		"initial_workspace_tracking", "middle_click_paste",
		"render_unfocused_fps", "disable_xdg_env_checks",
		"disable_hyprland_qtutils_check", "lockdead_screen_delay",
		"enable_anr_dialog", "anr_missed_pings",
	),
	"binds": set(
		"pass_mouse_when_bound", "scroll_event_delay",
		"workspace_back_and_forth", "hide_special_on_workspace_change",
		"allow_workspace_cycles", "workspace_center_on",
		"focus_preferred_method", "ignore_group_lock",
		"movefocus_cycles_fullscreen", "movefocus_cycles_groupfirst",
		"disable_keybind_grabbing",
		"window_direction_monitor_fallback", "allow_pin_fullscreen",
		"drag_threshold",
	),
	"xwayland": set(
		"enabled", "use_nearest_neighbor", "force_zero_scaling",
		"create_abstract_socket",
	),
	"opengl": set(
		"nvidia_anti_flicker",
	),
	"render": set(
		"explicit_sync", "explicit_sync_kms", "direct_scanout",
		"expand_undersized_textures", "xp_mode", "ctm_animation",
		"cm_fs_passthrough", "cm_enabled", "send_content_type",
	),
	"cursor": set(
		"sync_gsettings_theme", "no_hardware_cursors",
		"no_break_fs_vrr", "min_refresh_rate", "hotspot_padding",
		"inactive_timeout", "no_warps", "persistent_warps",
		"warp_on_change_workspace", "warp_on_toggle_special",
		"default_monitor", "zoom_factor", "zoom_rigid",
		"enable_hyprcursor", "hide_on_key_press", "hide_on_touch",
		"use_cpu_buffer", "warp_back_after_non_mouse_input",
	),
	"ecosystem": set(
		"no_update_news", "no_donation_nag", "enforce_permissions",
	),
	"experimental": set(
		"xx_color_management_v4",
	),
	"debug": set(
		"overlay", "damage_blink", "disable_logs", "disable_time",
		"damage_tracking", "enable_stdout_logs", "manual_crash",
		"suppress_errors", "watchdog_timeout", "disable_scale_checks",
		"error_limit", "error_position", "colored_stdout_logs", "pass",
		"full_cm_proto",
	),
	"dwindle": set(
		"pseudotile", "force_split", "preserve_split", "smart_split",
		"smart_resizing", "permanent_direction_override",
		"special_scale_factor", "split_width_multiplier",
		"use_active_for_splits", "default_split_ratio", "split_bias",
		"precise_mouse_move",
	),
	"master": set(
		"allow_small_split", "special_scale_factor", "mfact",
		"new_status", "new_on_top", "new_on_active", "orientation",
		"inherit_fullscreen", "always_keep_position", "drop_at_cursor",
		"slave_count_for_center_master",
	),
	"scrolling": set(
		"fullscreen_on_one_column", "column_width", "focus_fit_method",
		"follow_focus", "follow_min_visible", "explicit_column_widths",
		"direction", "wrap_focus", "wrap_swapcol",
	),
	"monocle": set(),
}

// hyprlandKeywords are the valid top-level commands outside any section.
var hyprlandKeywords = set(
	"monitor", "workspace", "windowrule", "windowrulev2", "layerrule",
	"animation", "bezier", "unbind", "submap", "exec", "exec-once",
	"execr", "execr-once", "exec-shutdown", "source", "env",
	"permission", "plugin", "gesture",
)

// hyprlandSpecialSections have dynamic keys lfce cannot know in
// advance: per-device input configs, plugin options, monitor blocks.
var hyprlandSpecialSections = set("device", "plugin", "monitorv2")

// bindFlags are the letters allowed after "bind", e.g. bindel, bindm.
const bindFlags = "lrcgoentmisdpu"

func isHyprlandBindKeyword(key string) bool {
	if !strings.HasPrefix(key, "bind") {
		return false
	}
	for _, flag := range key[4:] {
		if !strings.ContainsRune(bindFlags, flag) {
			return false
		}
	}
	return true
}

func hyprlandSectionNames() map[string]bool {
	names := make(map[string]bool, len(hyprlandSections))
	for name := range hyprlandSections {
		names[name] = true
	}
	return names
}
