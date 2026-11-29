# FUNCTIONS

Index of functions and methods in `_legacy/` (Frigate NVR, MIT).

3744 functions in 769 files: 2614 Python, 1127 TS/JS, 3 shell.

Notes:

- Python: module functions and class methods (`Class.method`). Nested
  functions and dunder methods (`__init__` etc.) are skipped.
- TS/JS: top-level functions and arrow functions only. Callbacks inside
  components are skipped.
- Descriptions are the first sentence of the docstring or JSDoc.
  Entries without one have no docstring in the source.
- Tests are left out (270 test files).
- Paths are relative to `_legacy/`.

## Sections

- [docker/main](#dockermain) (6)
- [docs](#docs) (1)
- [docs/scripts](#docsscripts) (38)
- [docs/src](#docssrc) (48)
- [frigate](#frigate) (117)
- [frigate/analytics](#frigateanalytics) (53)
- [frigate/api](#frigateapi) (327)
- [frigate/camera](#frigatecamera) (26)
- [frigate/comms](#frigatecomms) (177)
- [frigate/config](#frigateconfig) (127)
- [frigate/data_processing](#frigatedata_processing) (222)
- [frigate/db](#frigatedb) (12)
- [frigate/detectors](#frigatedetectors) (220)
- [frigate/embeddings](#frigateembeddings) (87)
- [frigate/events](#frigateevents) (25)
- [frigate/genai](#frigategenai) (130)
- [frigate/jobs](#frigatejobs) (117)
- [frigate/motion](#frigatemotion) (10)
- [frigate/notices](#frigatenotices) (28)
- [frigate/object_detection](#frigateobject_detection) (24)
- [frigate/output](#frigateoutput) (55)
- [frigate/ptz](#frigateptz) (49)
- [frigate/record](#frigaterecord) (66)
- [frigate/review](#frigatereview) (23)
- [frigate/service_manager](#frigateservice_manager) (38)
- [frigate/stats](#frigatestats) (53)
- [frigate/track](#frigatetrack) (63)
- [frigate/util](#frigateutil) (393)
- [frigate/video](#frigatevideo) (21)
- [generate_analytics_schema.py](#generate_analytics_schemapy) (2)
- [generate_api_auth_spec.py](#generate_api_auth_specpy) (22)
- [generate_config_translations.py](#generate_config_translationspy) (4)
- [migrations](#migrations) (82)
- [web](#web) (1)
- [web/src](#websrc) (1077)

## docker/main

### `docker/main/rootfs/usr/local/go2rtc/prepare_homekit.py`

- `open_nofollow`: Return an fd to a regular file at path, never following a symlink
- `normalize`: Keep only the homekit section, matching the previous yq/jq behavior
- `main`

### `docker/main/install_deps.sh`

- `install_ffmpeg`
- `fetch_intel_deb`

### `docker/main/install_s6_overlay.sh`

- `download_and_extract`

## docs

### `docs/docusaurus.config.ts`

- `createConfig`

## docs/scripts

### `docs/scripts/generate_ui_tabs.py`

- `process_file`: Process a single markdown file for initial injection of bare YAML blocks
- `regenerate_file`: Regenerate UI tabs in existing ConfigTabs blocks
- `check_file`: Check for drift between existing UI tabs and what would be generated
- `_normalize_whitespace`: Normalize whitespace for comparison (strip lines, collapse blanks)
- `_print_diff`: Print a unified diff between existing and generated UI content
- `_ensure_imports`: Ensure ConfigTabs/TabItem/NavPath imports are present in the file
- `main`
- `_run_inject`: Run default mode: preview or inject bare YAML blocks
- `_run_regenerate`: Run regenerate mode: update existing ConfigTabs blocks
- `_run_check`: Run check mode: detect drift without modifying files

### `docs/scripts/lib/i18n_loader.py`

- `load_i18n`: Load and merge all relevant i18n files
- `get_field_label`: Look up the UI label for a field
- `get_field_description`: Look up the UI description for a field
- `get_value_label`: Look up the display label for an enum/option value
- `get_section_label`: Get the top-level label for a config section

### `docs/scripts/lib/nav_map.py`

- `get_nav_path`: Get the full navigation path for a config section
- `detect_level`: Detect whether a config section is global, camera, enrichment, or system

### `docs/scripts/lib/schema_loader.py`

- `load_schema`: Generate and return the full JSON schema for FrigateConfig
- `resolve_ref`: Resolve a $ref pointer within the schema
- `resolve_schema_node`: Resolve a schema node, following $ref and allOf if present
- `get_section_schema`: Get the resolved schema for a top-level config section
- `get_field_info`: Get schema info for a specific field path within a section
- `is_boolean_field`: Check if a schema node represents a boolean field
- `is_enum_field`: Check if a schema node is an enum
- `is_object_field`: Check if a schema node is an object with properties

### `docs/scripts/lib/section_config_parser.py`

- `_extract_string_array`: Extract a string array value from TypeScript object literal text
- `_parse_section_file`: Parse a single section config .ts file
- `load_section_configs`: Load all section configs from TypeScript files
- `get_hidden_fields`: Get the set of hidden fields for a section at a given level
- `get_advanced_fields`: Get the set of advanced fields for a section

### `docs/scripts/lib/ui_generator.py`

- `_format_value`: Format a YAML value for UI display
- `_build_field_label`: Build the display label for a field using i18n labels
- `_is_hidden`: Check if a field should be hidden from UI output
- `generate_ui_content`: Generate UI tab markdown content for a YAML block
- `wrap_with_config_tabs`: Wrap UI content and YAML in ConfigTabs markup

### `docs/scripts/lib/yaml_extractor.py`

- `extract_yaml_blocks`: Extract all YAML fenced code blocks from markdown content
- `extract_config_tabs_blocks`: Extract existing ConfigTabs blocks from markdown content
- `get_leaf_paths`: Walk a parsed YAML dict and return all leaf key paths with values

## docs/src

### `docs/src/components/AnalyticsFields/index.jsx`

- `resolve`
- `rows`
- `AnalyticsFields`

### `docs/src/components/CommunityBadge/index.jsx`

- `CommunityBadge`

### `docs/src/components/ConfigTabs/index.jsx`

- `ConfigTabs`

### `docs/src/components/DockerComposeGenerator/DockerComposeGenerator.tsx`

- `renderHelpText`: Simple markdown-link-to-React renderer for help text
- `DockerComposeGenerator`

### `docs/src/components/DockerComposeGenerator/components/DeviceSelector.tsx`

- `getIconType`: Determine the icon type from the icon string: - Starts with "<svg" →...
- `hasBackgroundProps`: Check if the style object contains background-* properties,...
- `toCssVars`: Convert a style object to CSS custom properties (e.g
- `DeviceIcon`
- `DeviceCard`
- `DeviceSelector`

### `docs/src/components/DockerComposeGenerator/components/GeneratedOutput.tsx`

- `GeneratedOutput`

### `docs/src/components/DockerComposeGenerator/components/HardwareOptions.tsx`

- `renderDescription`
- `HardwareCheckbox`
- `HardwareOptions`

### `docs/src/components/DockerComposeGenerator/components/NvidiaGpuConfig.tsx`

- `NvidiaGpuConfig`

### `docs/src/components/DockerComposeGenerator/components/OtherOptions.tsx`

- `getTimezoneList`
- `OtherOptions`

### `docs/src/components/DockerComposeGenerator/components/PortConfig.tsx`

- `PortItem`
- `PortConfigSection`

### `docs/src/components/DockerComposeGenerator/components/StoragePaths.tsx`

- `StoragePaths`

### `docs/src/components/DockerComposeGenerator/generator/index.ts`

- `deviceLine`
- `volumeLine`
- `buildImage`
- `buildDevices`
- `buildVolumes`
- `buildPorts`
- `buildEnvironment`
- `buildDeploy`
- `buildRuntime`
- `buildExtraHosts`
- `buildSecurityOpt`
- `buildPrivileged`: Emit privileged mode only for hardware that genuinely cannot work...
- `generateDockerCompose`: Generate a docker-compose YAML string from the given input

### `docs/src/components/DockerComposeGenerator/hooks/useConfigGenerator.ts`

- `useConfigGenerator`: Main hook that holds all form state and generates the Docker Compose...

### `docs/src/components/FaqItem/index.jsx`

- `FaqItem`

### `docs/src/components/LanguageAlert/index.jsx`

- `LanguageAlert`

### `docs/src/components/ModelConfigDropdown/index.jsx`

- `renderBlocks`
- `renderMarkdown`
- `Markdown`
- `RecommendedBadge`
- `ModelConfigDropdown`

### `docs/src/components/NavPath/index.jsx`

- `NavPath`

### `docs/src/components/ShmCalculator/index.jsx`

- `frameMb`
- `ShmCalculator`

### `docs/src/theme/Navbar/index.js`

- `Navbar`

## frigate

### `frigate/__main__.py`

- `main`

### `frigate/app.py`

- `FrigateApp.config`: The current config, not the one Frigate booted with
- `FrigateApp.ensure_dirs`
- `FrigateApp.init_debug_replay_manager`
- `FrigateApp.init_camera_metrics`
- `FrigateApp.init_queues`
- `FrigateApp.init_database`
- `FrigateApp.init_go2rtc`
- `FrigateApp.init_recording_manager`
- `FrigateApp.init_review_segment_manager`
- `FrigateApp.init_embeddings_manager`
- `FrigateApp.bind_database`: Bind db to the main process
- `FrigateApp.check_db_data_migrations`
- `FrigateApp.install_notice_registry`
- `FrigateApp.init_embeddings_client`
- `FrigateApp.init_inter_process_communicator`
- `FrigateApp.init_onvif`
- `FrigateApp.init_dispatcher`
- `FrigateApp.init_profile_manager`
- `FrigateApp.ensure_detector_dependencies`: Install runtimes for the configured detector types
- `FrigateApp.start_detectors`
- `FrigateApp.start_ptz_autotracker`
- `FrigateApp.start_detected_frames_processor`
- `FrigateApp.start_video_output_processor`
- `FrigateApp.start_camera_processor`
- `FrigateApp.start_audio_processor`
- `FrigateApp.start_timeline_processor`
- `FrigateApp.start_event_processor`
- `FrigateApp.start_event_cleanup`
- `FrigateApp.start_record_cleanup`
- `FrigateApp.start_storage_maintainer`
- `FrigateApp.start_stats_emitter`
- `FrigateApp.start_analytics_reporter`
- `FrigateApp.start_watchdog`
- `FrigateApp.init_auth`
- `FrigateApp.start`
- `FrigateApp.stop`

### `frigate/debug_replay.py`

- `DebugReplayManager.active`: True from mark_starting until clear_session
- `DebugReplayManager.mark_starting`: Synchronously claim the session before the job runner starts
- `DebugReplayManager.mark_session_ready`: Record the on-disk clip path after the camera has...
- `DebugReplayManager.clear_session`: Reset session pointers without publishing camera removal
- `DebugReplayManager._clear_locked`
- `DebugReplayManager.update_config`: Carry the published replay camera into a newly swapped-in...
- `DebugReplayManager.publish_camera`: Build the in-memory replay camera config and publish the...
- `DebugReplayManager.stop`: Cancel any in-flight startup job and tear down the active session
- `DebugReplayManager._build_camera_config_dict`: Build a camera config dictionary for the...
- `DebugReplayManager._cleanup_db`: Defensively remove any database rows for the replay camera
- `DebugReplayManager._cleanup_files`: Remove filesystem artifacts for the replay camera
- `cleanup_replay_cameras`: Remove any stale replay camera artifacts on startup
- `async debug_replay_auto_stop_watchdog`: Auto-stop debug replay sessions that exceed...

### `frigate/ffmpeg_presets.py`

- `LibvaGpuSelector.__get_valid_gpus`: Get valid libva GPUs
- `LibvaGpuSelector.get_gpu_arg`
- `parse_preset_hardware_acceleration_decode`: Return the correct preset if in preset format...
- `parse_preset_hardware_acceleration_scale`: Return the correct scaling preset or default...
- `parse_preset_hardware_acceleration_encode`: Return the correct scaling preset or default...
- `parse_preset_input`: Return the correct preset if in preset format otherwise return None
- `parse_preset_output_record`: Return the correct preset if in preset format otherwise return None

### `frigate/log.py`

- `setup_logging`
- `_stop_logging`
- `apply_log_levels`
- `reopen_std_streams`
- `LogPipe.cleanup_log`: Cleanup the log line to remove sensitive info and string tokens
- `LogPipe.fileno`: Return the write file descriptor of the pipe
- `LogPipe.run`: Run the thread, logging everything
- `LogPipe.dump`
- `LogPipe.close`: Close the write end of the pipe
- `LogRedirect.write`
- `LogRedirect._process_line`
- `LogRedirect.flush`
- `__redirect_fd_to_queue`: Redirect file descriptor 1 (stdout) to a pipe and capture output in...
- `redirect_output_to_logger`: Decorator to redirect both Python sys.stdout/stderr and C-level...
- `suppress_os_output`: A decorator that suppresses all output (stdout and stderr) at the...
- `suppress_stderr_during`: Context manager to suppress stderr output during a specific operation

### `frigate/models.py`

- `User.get_allowed_cameras`

### `frigate/plus.py`

- `add_hailo_alias`: Name the hailo detector by its current key as well as its old one
- `load_plus_model_info`: Read a Frigate+ model's cached info file
- `parse_retry_after`: Read the number of seconds to wait from a Retry-After header
- `get_jpg_bytes`
- `_is_usable_token`: Whether a Frigate+ token response has a usable token and expiry
- `PlusApi.rate_limit_remaining`: Seconds until Frigate+ accepts requests again, or None if not...
- `PlusApi._note_rate_limit`: Remember how long Frigate+ asked us to wait
- `PlusApi._raise_if_rate_limited`
- `PlusApi._check_rate_limit`
- `PlusApi._refresh_token_if_needed`
- `PlusApi._get_authorization_header`
- `PlusApi._request`: Make an authenticated Frigate+ request
- `PlusApi._get`
- `PlusApi._post`
- `PlusApi._put`
- `PlusApi.is_active`
- `async PlusApi.validate_key`: Check the configured API key against the Frigate+ server
- `PlusApi.upload_image`
- `PlusApi.add_false_positive`
- `PlusApi.add_annotation`
- `PlusApi.get_model_download_url`
- `PlusApi.get_model_info`
- `PlusApi.get_models`

### `frigate/storage.py`

- `StorageMaintainer._recording_stream_types`: Return the stream types the camera is currently...
- `StorageMaintainer.expected_hourly_bandwidth`: Return the MB/hr the cameras are expected to write
- `StorageMaintainer._recent_stream_bandwidth`: Average MB/s over a stream's most recent rows,...
- `StorageMaintainer._stream_sample_count`: Count a stream's non-zero segments, stopping at the...
- `StorageMaintainer._needs_refresh`: Return whether a stream the camera records still lacks samples
- `StorageMaintainer.calculate_camera_bandwidth`: Calculate an average MB/hr for each camera
- `StorageMaintainer.calculate_camera_usages`: Calculate the storage usage of each camera
- `StorageMaintainer.check_storage_needs_cleanup`: Return if storage needs cleanup
- `StorageMaintainer.reduce_storage_consumption`: Remove oldest hour of recordings
- `StorageMaintainer.run`: Check every 5 minutes if storage needs to be cleaned up
- `StorageMaintainer._maintain_once`

### `frigate/timeline.py`

- `TimelineProcessor.run`
- `TimelineProcessor.insert_or_save`: Insert into db or cache
- `TimelineProcessor.handle_object_detection`: Handle object detection
- `TimelineProcessor.handle_api_entry`

### `frigate/watchdog.py`

- `MonitoredProcess.is_restarting_too_fast`
- `FrigateWatchdog.register`: Register a FrigateProcess for monitoring and automatic restart
- `FrigateWatchdog._check_process`
- `FrigateWatchdog._check_detectors`
- `FrigateWatchdog.run`

## frigate/analytics

### `frigate/analytics/collectors/cameras.py`

- `height_bucket`: The nearest standard resolution bucket for a detect height
- `fps_bucket`: The bucket for a detect fps
- `retain_bucket`: The bucket for a retention period in days
- `preset_key`: The preset's name, custom for hand written args, or none
- `is_restream`: Whether an input reads from the local go2rtc restream
- `role_input`: The camera's first input with the given role
- `object_masks`: Camera and per-label object masks, minus the global_<id> filter copies
- `collect`: Count camera settings across the cameras enabled in config

### `frigate/analytics/collectors/common.py`

- `closed`: The member for a value, or the fallback for one the enum doesn't know
- `rate`: A finite, non-negative number rounded to 2 decimals, else 0
- `histogram`: Drop the empty buckets, since an absent key means zero

### `frigate/analytics/collectors/detection.py`

- `model_source`: Default, Frigate+ (a cached model next to its info file), or custom
- `collect`: Describe each configured model and its measured inference speed

### `frigate/analytics/collectors/features.py`

- `enrichment_device`: Map a runner's device label, like "CUDA" or "OpenVINO GPU.0,CPU"
- `model_name`: The model's config value as a string
- `semantic_model`: A built-in Jina model, or genai for any GenAI provider name
- `transcription_model`: Whisper, or genai for any GenAI provider name
- `users`: Count users by role, with any custom role counted as custom
- `collect`: Report which enrichments and integrations are configured

### `frigate/analytics/collectors/hardware.py`

- `cpu_model`: The board model on ARM boards, else the CPU's model name
- `gpus`: GPUs with a stats entry, by vendor and capped name
- `decode_families`: Hardware decode families the host supports
- `detection_hardware`: Detection accelerators found by the hardware probe, by unit count
- `storage`: Filesystem, size, and usage of the recordings volume
- `collect`: Describe the host: CPU, memory, GPUs, decoders, detectors, storage

### `frigate/analytics/collectors/health.py`

- `notice_counts`: Counts since the install ID was created, per reportable kind
- `collect`: Read health figures from the latest stats and notice counts

### `frigate/analytics/collectors/install.py`

- `image_variant`: The published image from the build-time FRIGATE_IMAGE_VARIANT, dev...
- `install_type`: How Frigate runs; the add-on is a container too, so it's checked first
- `arch`: The CPU architecture for a platform.machine() value
- `kernel`: The major.minor of a kernel release string, or unknown
- `ffmpeg_source`: Classify the configured ffmpeg.path, applying resolve_ffmpeg_path's...
- `collect`: Describe the Frigate version, image, install method, and platform

### `frigate/analytics/report.py`

- `build_report`: Run every collector; one that fails sends its section as null
- `gather_context`: Snapshot the config, latest stats, and notice counts for one report
- `preview_report`: The report the next send would carry, without sending it

### `frigate/analytics/reporter.py`

- `saved_consent`: telemetry.analytics as saved in the config file, or None if unreadable
- `AnalyticsReporter._next_interval`
- `AnalyticsReporter.run`: Tick every wake until stopped; a failed tick never ends the thread
- `AnalyticsReporter._on_config`
- `AnalyticsReporter._apply_consent`
- `AnalyticsReporter._new_identity`
- `AnalyticsReporter.tick`: Apply consent and send a report when one is due
- `AnalyticsReporter._due`
- `AnalyticsReporter._send`

### `frigate/analytics/schema.py`

- `_preset_keys`
- `metric`: Declare a report field; the description and flag land in the schema
- `count`: Declare a non-negative count field

### `frigate/analytics/state.py`

- `new_state`: A fresh install ID that has never attempted a report
- `load_state`: The saved state, or None when the file is missing or unusable
- `save_state`: Write the state atomically, returning False when it can't be written
- `delete_state`: Forget the install ID, so a later opt-in starts a fresh identity

### `frigate/analytics/transport.py`

- `send_report`: Send one report

## frigate/api

### `frigate/api/analytics.py`

- `get_analytics_preview`: Get the analytics report Frigate would send next, without sending it

### `frigate/api/app.py`

- `is_healthy`
- `config_schema`
- `version`
- `stats`
- `stats_history`
- `metrics`: Expose Prometheus metrics endpoint and update metrics with latest stats
- `genai_models`
- `genai_roles`
- `async genai_probe`
- `config`
- `_drop_ffmpeg_args`
- `_redact_go2rtc_credentials`: Redact go2rtc secrets outside of stream URLs, in place
- `get_profiles`: List all available profiles and the currently active profile
- `get_active_profile`: Get the currently active profile
- `ffmpeg_presets`: Return available ffmpeg preset keys for config UI usage
- `config_raw_paths`: Admin-only endpoint that returns camera paths and go2rtc streams...
- `config_raw`
- `_go2rtc_config`: Load the go2rtc section and environment_vars with the same loader...
- `_restricted_go2rtc_response`: Reject config changes that add restricted go2rtc sources or options
- `config_save`
- `_restore_masked_camera_paths`: Substitute incoming masked camera paths with the saved ones
- `_resolve_frigate_vars`: Resolve {FRIGATE_*} placeholders the way /config shows them
- `_saved_config_from_memory`: Shape the in-memory camera inputs like the saved YAML
- `_config_data_to_updates`: Flatten a /config/set payload after restoring masked credentials
- `_holds_masked_value`
- `_find_masked_update`: Return an error naming the first update that still holds a masked value
- `_config_set_in_memory`: Apply config changes in-memory only, without writing to YAML
- `_config_path_exists`: Return whether a dotted config path is present in parsed yaml
- `config_set`
- `vainfo`
- `nvinfo`
- `async logs`: Get logs for the requested service (frigate/nginx/go2rtc)
- `restart`
- `sync_media`: Start async media sync job - remove orphaned files
- `get_media_sync_current`: Get the current running media sync job, if any
- `get_media_sync_status`: Get the status of a specific media sync job
- `get_labels`
- `get_sub_labels`
- `categorized_object_names`
- `get_audio_labels`
- `plusModels`
- `async validate_plus_key`: Validate the configured Frigate+ API key with the Frigate+ server
- `get_recognized_license_plates`
- `timeline`
- `hourly_timeline`: Get hourly summary for timeline

### `frigate/api/auth.py`

- `require_admin_by_default`: Global admin requirement dependency for all endpoints by default
- `_is_authenticated`: Helper to determine if a request is from an authenticated user
- `allow_public`: Override dependency to allow unauthenticated access to an endpoint
- `allow_any_authenticated`: Override dependency to allow any request that passed through the...
- `first_time_login`: Return whether the admin first-time login help flag is set in config
- `RateLimiter.set_limit`
- `RateLimiter.get_limit`
- `FailedLoginTracker.record`: Count a failed login toward the user's open burst, or open a new one
- `get_remote_addr`
- `_cleanup_first_load_seen`: Cleanup expired entries in the in-memory first-load cache
- `get_jwt_secret`
- `hash_password`
- `verify_password`
- `validate_password_strength`: Validate password strength
- `create_encoded_jwt`
- `_user_session`
- `load_user_sessions`: Map each username to its role and password change time for /auth
- `refresh_user_session`: Sync the /auth session map after a user is created, changed or deleted
- `is_secure_request`: Check the cookie setting and nginx's forwarded scheme for HTTPS
- `set_jwt_cookie`
- `async get_current_user`
- `require_role`
- `resolve_role`: Determine the effective role for a request based on proxy headers...
- `auth`
- `profile`
- `logout`
- `login`
- `get_users`
- `create_user`
- `delete_user`
- `async update_password`
- `async update_role`
- `async require_camera_access`: Dependency to enforce camera access based on user role
- `_get_stream_owner_cameras`
- `_is_existing_go2rtc_stream`: Check that `stream_name` names a stream go2rtc already knows about
- `_is_go2rtc_stream_proxy_request`
- `_is_cross_origin_stream_request`
- `deny_response_for_go2rtc_stream`: Block go2rtc live-stream requests the current role may not make
- `async require_go2rtc_stream_access`: Dependency to enforce go2rtc stream access based on...
- `async get_allowed_cameras_for_filter`: Dependency to get allowed_cameras for filtering lists
- `async require_full_camera_access`: Dependency for endpoints returning data that spans every...

### `frigate/api/camera.py`

- `_is_valid_host`: Validate that the host is in a valid format
- `_clean_stream`: Mask producer urls for admins; others get only producer medias
- `async go2rtc_streams`
- `go2rtc_camera_stream`
- `go2rtc_add_stream`: Add or update a go2rtc stream configuration
- `go2rtc_delete_stream`: Delete a go2rtc stream
- `async go2rtc_stream_bitrate`: Measure a go2rtc stream's bitrate over a few seconds
- `ffprobe`
- `async keyframe_analysis`: Probe a camera's record stream and classify its keyframe spacing
- `ffprobe_snapshot`: Get a snapshot from a stream URL using ffmpeg
- `reolink_detect`: Detect Reolink camera capabilities and recommend optimal protocol
- `_extract_fps`: Extract FPS from ffprobe avg_frame_rate / r_frame_rate string (e.g.,...
- `_build_digest_transport`: Build a zeep transport backed by an httpx client using HTTP digest auth
- `async _connect_onvif_camera`: Connect to an ONVIF device, trying both WS-Security password...
- `_supports_continuous_pan_tilt`: Whether any PTZ node advertises continuous pan/tilt velocity
- `async onvif_probe`: Probe a single ONVIF device to determine capabilities
- `async delete_camera`: Delete a camera and all its associated data
- `camera_set`: Set a camera feature state

### `frigate/api/chat.py`

- `get_tools`: Get list of available tools for LLM function calling
- `_embeddings_language`: Return the language capability of the configured embeddings model
- `_resolve_zones`: Map zone names to their canonical config keys, case-insensitively
- `async _execute_search_objects`: Execute the search_objects tool
- `async _execute_search_objects_semantic`: Search objects via fused thumbnail + description...
- `async _execute_find_similar_objects`: Execute the find_similar_objects tool
- `async execute_tool`: Execute a tool function call
- `async _execute_get_live_context`
- `async _get_live_frame_image_url`: Fetch the current live frame for a camera as a base64 data URL
- `_encode_frame_data_url`: Downscale a BGR frame and encode it as a JPEG data URL for the model
- `_request_roles`: Roles from the auth proxy header, split on the configured separator
- `async _execute_set_camera_state`
- `_execute_get_categorized_object_names`
- `_execute_get_export_cases`: List export cases with how many accessible exports each one holds
- `async _execute_create_export`: Queue a recording export, optionally attached to an existing case
- `async _execute_get_event_image`: Attach an event's thumbnail or snapshot for a vision model...
- `async _execute_tool_internal`: Internal helper to execute a tool and return the result as a dict
- `async _execute_start_camera_watch`
- `_can_cancel_watch_job`: Admins can cancel any watch job; other users only jobs they started
- `_execute_stop_camera_watch`
- `_execute_get_profile_status`: Return profile status including active profile and activation...
- `_execute_get_recap`: Fetch review segments with GenAI metadata for a time period
- `_pending_tool_calls_from_tail`: Return the tool calls of a trailing assistant message, if any
- `_with_server_ids`: Give each model tool call a unique id
- `_tool_calls_awaiting_approval`: Return the write tool calls the user still has to decide on
- `_rejection_message`: User message telling the model a rejected call should not proceed
- `async _execute_pending_tools`: Execute a list of tool calls
- `async chat_completion`: Chat completion endpoint with tool calling support
- `async start_vlm_monitor`
- `async get_vlm_monitor`
- `async cancel_vlm_monitor`

### `frigate/api/chat_util.py`

- `chunk_content`: Yield content in word-aware chunks for streaming
- `format_local_time`: Format a unix timestamp as the server-local string quoted to users
- `format_events_with_local_time`: Add human-readable local start/end times to each event for...
- `distance_to_score`: Convert a cosine distance to a [0, 1] similarity score
- `fuse_scores`: Weighted fusion of visual and description similarity scores
- `parse_iso_to_timestamp`: Parse an ISO-8601 string as server-local time -> unix timestamp
- `hydrate_event`: Convert an Event row into the dict shape returned by...

### `frigate/api/classification.py`

- `invalid_name_response`: Response for a name that cannot be used as a path component
- `get_faces`
- `reclassify_face`
- `train_face`
- `async create_face`
- `register_face`
- `recognize_face`
- `reclassify_face_image`
- `deregister_faces`
- `rename_face`
- `reprocess_license_plate`
- `reindex_embeddings`
- `transcribe_audio`
- `get_classification_dataset`
- `get_custom_attributes`
- `get_classification_images`
- `async train_configured_model`
- `delete_classification_dataset_images`
- `reclassify_classification_image`
- `rename_classification_category`
- `categorize_classification_image`
- `create_classification_category`
- `delete_classification_train_images`
- `async generate_state_examples`: Generate examples for state classification
- `async generate_object_examples`: Generate examples for object classification
- `delete_classification_model`

### `frigate/api/config_util.py`

- `publish_camera_section_updates`: Broadcast every camera's re-resolved value for a global section
- `swap_runtime_config`: Point every long-lived collaborator at a newly parsed config object

### `frigate/api/debug_replay.py`

- `async start_debug_replay`: Start a debug replay session asynchronously
- `async start_debug_replay_from_export`: Start a debug replay session from an existing export
- `get_debug_replay_status`: Get the current replay session status
- `async stop_debug_replay`: Stop the active replay session

### `frigate/api/defs/query/media_query_parameters.py`

- `Extension.get_mime_type`

### `frigate/api/defs/request/batch_export_body.py`

- `BatchExportBody.validate_case_target`

### `frigate/api/event.py`

- `_build_attribute_filter_clause`
- `events`
- `events_explore`
- `async event_ids`
- `events_search`
- `events_summary`
- `async event`
- `async send_to_plus`
- `async false_positive`
- `async set_sub_label`
- `async set_plate`
- `async set_attributes`
- `async set_description`
- `async regenerate_description`
- `generate_description_embedding`
- `async delete_single_event`
- `async delete_event`
- `async delete_events`
- `create_event`
- `async end_event`
- `create_trigger_embedding`
- `update_trigger_embedding`
- `delete_trigger_embedding`
- `get_triggers_status`

### `frigate/api/export.py`

- `_generate_id`
- `_generate_export_id`
- `_create_export_case_record`
- `_validate_camera_name`
- `_validate_export_case`
- `_sanitize_existing_image`
- `_no_recordings_message`
- `_validate_export_source`
- `_get_item_recording_export_errors`: Return {item_index: error message} for items with invalid...
- `_build_export_job`
- `_export_case_to_dict`
- `get_exports`
- `get_export_cases`
- `create_export_case`
- `get_export_case`
- `_StreamingZipBuffer.write`
- `_StreamingZipBuffer.tell`
- `_StreamingZipBuffer.flush`
- `_StreamingZipBuffer.drain`
- `_unique_archive_name`: Zip entry name for an export, de-duplicated within the archive
- `_archive_entry`: Zip entry stamped with the export's recording start time
- `_stream_case_archive`: Yield bytes of a zip archive built from the given exports' mp4 files
- `_content_disposition`: Build an attachment Content-Disposition that survives non-ASCII names
- `download_export_case`
- `update_export_case`
- `delete_export_case`
- `get_active_export_jobs`
- `async get_export_job_status`
- `export_recordings_batch`
- `export_recording`
- `async export_rename`
- `export_recording_custom`
- `async get_export`
- `_get_files_in_use`: Get set of export filenames currently in use by ffmpeg
- `bulk_delete_exports`
- `bulk_reassign_exports`

### `frigate/api/fastapi_app.py`

- `check_csrf`
- `create_fastapi_app`

### `frigate/api/hardware.py`

- `probe_hardware`: Get the object detection hardware attached to this system
- `hwaccel_recommendation`: Get the hardware decoding this system can do

### `frigate/api/media.py`

- `_resolve_cache_age`: Return max_cache_age as an int
- `async mjpeg_feed`
- `imagestream`
- `_resolve_snapshot_settings`
- `async camera_ptz_info`
- `async latest_frame`
- `async get_snapshot_from_recording`
- `async submit_recording_snapshot_to_plus`
- `_read_stderr_tail`: Read back the last CLIP_STDERR_LOG_BYTES of a captured stderr file
- `_run_clip_download`: Stream an ffmpeg concat remux to the client, always cleaning up after it
- `async recording_clip`
- `_build_vod_clip`: Build one nginx-vod clip dict + duration (ms) for a recording row...
- `async _vod_response`: Build an nginx-vod mapping JSON for a camera over a timestamp range
- `async vod_ts`
- `async vod_hour_no_timezone`: VOD for specific hour
- `async vod_hour`
- `async vod_event`
- `async vod_clip`
- `async vod_ts_stream`: VOD for a timestamp range pinned to one stream type
- `async event_snapshot`
- `async event_thumbnail`
- `grid_snapshot`
- `clear_region_grid`: Clear the region grid for a camera
- `async event_snapshot_clean`
- `async event_clip`
- `async review_clip`
- `async event_preview`
- `async preview_gif`
- `async preview_mp4`
- `async review_preview`
- `async preview_thumbnail`: Get a thumbnail from the cached preview frames
- `async label_thumbnail`
- `async label_clip`
- `async label_snapshot`: Returns the snapshot image from the latest event for the given...

### `frigate/api/media_auth.py`

- `split_request_uri`: Split a raw request URI into its path and query string
- `normalize_request_path`: Normalize a raw request path the way nginx does before matching...
- `extract_path`: Return the decoded path component of nginx's `X-Original-URL` header
- `resolve_media_uri`: Classify a URI and return the owning camera if applicable
- `_resolve_recording`
- `_resolve_clip`
- `_longest_prefix_camera`
- `_camera_from_clip_filename`: Match a flat clip filename `{camera}-{event_id}[-clean].{ext}`...
- `_camera_from_thumb_filename`: Match a review thumbnail filename `thumb-{camera}-{review_id}.webp`
- `_resolve_export`
- `_export_camera`
- `check_camera_access`: Return True iff `role` may access `camera`
- `is_role_restricted`: True if `role` has a non-empty allow-list (i.e
- `deny_response_for_media_uri`: Decide whether the current role should be blocked from...

### `frigate/api/motion_search.py`

- `_per_user_identity`: Return the requesting user, or None when callers share one identity
- `async start_motion_search`: Start an async motion search job
- `async get_motion_search_status_endpoint`: Get the status of a motion search job
- `async cancel_motion_search_endpoint`: Cancel an active motion search job

### `frigate/api/notices.py`

- `get_notices`: Get notices, most severe first
- `get_notice_stats`: Get lifetime occurrence counts per notice kind
- `get_muted_checks`: Get the muted config and stream check rows, newest first
- `unhide_all_notices`: Show every acknowledged and muted notice and check row again
- `acknowledge_notice`: Hide a notice until it happens again
- `mute_notice`: Hide a notice or a config or stream check row for good
- `unhide_notice`: Show an acknowledged or muted notice or check row again

### `frigate/api/notification.py`

- `_validate_subscription`: Return a reason the subscription is unusable, or None when it is valid
- `get_vapid_pub_key`
- `register_notifications`

### `frigate/api/plus_util.py`

- `plus_rate_limited_response`: Tell the client Frigate+ is rate limiting requests and how long...

### `frigate/api/preview.py`

- `preview_ts`: Get all mp4 previews relevant for time period
- `preview_hour`: Get all mp4 previews relevant for time period given the timezone
- `_get_preview_frame_listing`: Return the sorted preview_frames listing, cached until the dir...
- `get_preview_frames_from_cache`: Get list of cached preview frames

### `frigate/api/record.py`

- `get_recordings_storage_usage`
- `async all_recordings_summary`: Returns true/false by day indicating if recordings exist
- `async recordings_summary`: Returns hourly summary for recordings of given camera
- `async recordings_coverage`: Returns merged recording coverage spans plus codec compatibility
- `async recordings`: Return specific camera recordings between the given 'after'/'end' times
- `async no_recordings`: Get time ranges with no recordings
- `delete_recordings`: Delete recordings in the specified time range

### `frigate/api/review.py`

- `get_label_clause`: Build a clause matching a label within a review segment's data
- `async review`
- `async review_ids`
- `async review_summary`
- `async set_multiple_reviewed`
- `delete_reviews`
- `motion_activity`: Get motion and audio activity
- `async get_review_from_event`
- `async get_review`
- `async regenerate_review_description`
- `async set_not_reviewed`
- `generate_review_summary`

## frigate/camera

### `frigate/camera/activity_manager.py`

- `CameraActivityManager.__init_camera`
- `CameraActivityManager.__rebuild_zone_labels`: Rebuild zone label tracking after a runtime...
- `CameraActivityManager.update_activity`
- `CameraActivityManager.compare_camera_activity`
- `CameraActivityManager.stop`
- `AudioActivityManager.__init_camera`
- `AudioActivityManager.update_activity`
- `AudioActivityManager.compare_audio_activity`
- `AudioActivityManager.expire_all`

### `frigate/camera/maintainer.py`

- `CameraMaintainer.__ensure_camera_stop_event`
- `CameraMaintainer.__init_historical_regions`
- `CameraMaintainer.__calculate_shm_frame_count`
- `CameraMaintainer.__start_camera_processor`
- `CameraMaintainer.__start_camera_capture`
- `CameraMaintainer.__stop_camera_capture_process`
- `CameraMaintainer.__unlink_camera_frame_slots`: Drop the camera's per-frame YUV SHM segments...
- `CameraMaintainer.__stop_camera_process`
- `CameraMaintainer.run`

### `frigate/camera/state.py`

- `CameraState.get_current_frame`
- `CameraState.finished`
- `CameraState.on`
- `CameraState._discard_stale_resolution_state`: Drop tracked state when the camera's detect...
- `CameraState.update`
- `CameraState.send_mqtt_snapshot`
- `CameraState.save_manual_event_image`
- `CameraState.shutdown`

## frigate/comms

### `frigate/comms/base_communicator.py`

- `Communicator.attach_dispatcher`: Receive the owning dispatcher
- `Communicator.start`: Start background I/O after receiver wiring is complete
- `Communicator.publish`: Send data via specific protocol
- `Communicator.subscribe`: Pass receiver so communicators can pass commands
- `Communicator.stop`: Stop the communicator

### `frigate/comms/config_updater.py`

- `ConfigPublisher.publish`: There is no communication back to the processes
- `ConfigPublisher.stop`
- `ConfigSubscriber.check_for_update`: Returns updated config or None if no update
- `ConfigSubscriber.stop`

### `frigate/comms/detections_updater.py`

- `DetectionSubscriber.check_for_update`
- `DetectionSubscriber._return_object`

### `frigate/comms/dispatcher.py`

- `Dispatcher.start_communicators`: Start communicators after dispatcher wiring is fully initialized
- `Dispatcher.is_command_topic`: Whether a prefix-stripped topic maps to a command handler
- `Dispatcher._build_camera_activity_snapshot`: Build the current runtime activity snapshot for...
- `Dispatcher.publish_runtime_snapshot`: Publish the runtime snapshot for newly connected listeners
- `Dispatcher._receive`: Handle receiving of payload from communicators
- `Dispatcher.publish`: Handle publishing to communicators
- `Dispatcher.publish_local`: Publish to every communicator except MQTT
- `Dispatcher._publish_notices`
- `Dispatcher.stop`
- `Dispatcher.apply_runtime_state`: Replay persisted runtime overrides through the camera...
- `Dispatcher.restore_runtime_state`: Replay persisted runtime overrides once Frigate startup...
- `Dispatcher.clear_runtime_state_for_yaml_keys`: Clear stored runtime overrides for YAML keys...
- `Dispatcher.clear_runtime_state`: Wipe every stored runtime override
- `Dispatcher.clear_runtime_state_for_camera`: Drop all persisted runtime overrides for a...
- `Dispatcher.reapply_runtime_state_to_config`: Re-apply persisted runtime overrides to the...
- `Dispatcher._on_detect_command`: Callback for detect topic
- `Dispatcher._on_enabled_command`: Callback for camera topic
- `Dispatcher._on_motion_command`: Callback for motion topic
- `Dispatcher._on_motion_improve_contrast_command`: Callback for improve_contrast topic
- `Dispatcher._on_ptz_autotracker_command`: Callback for ptz_autotracker topic
- `Dispatcher._on_motion_contour_area_command`: Callback for motion contour topic
- `Dispatcher._on_motion_threshold_command`: Callback for motion threshold topic
- `Dispatcher._on_global_notification_command`: Callback for global notification topic
- `Dispatcher._on_profile_command`: Callback for profile/set topic
- `Dispatcher._on_audio_command`: Callback for audio topic
- `Dispatcher._on_audio_transcription_command`: Callback for live audio transcription topic
- `Dispatcher._on_recordings_command`: Callback for recordings topic
- `Dispatcher._on_snapshots_command`: Callback for snapshots topic
- `Dispatcher._on_ptz_command`: Callback for ptz topic
- `Dispatcher._on_birdseye_command`: Callback for birdseye topic
- `Dispatcher._on_birdseye_modes_command`: Callback for birdseye mode topic
- `Dispatcher._on_camera_notification_command`: Callback for camera level notifications topic
- `Dispatcher._on_camera_notification_suspend`: Callback for camera level notifications suspend...
- `Dispatcher._on_alerts_command`: Callback for alerts topic
- `Dispatcher._on_detections_command`: Callback for detections topic
- `Dispatcher._on_object_description_command`: Callback for object description topic
- `Dispatcher._on_review_description_command`: Callback for review description topic
- `Dispatcher._on_motion_mask_command`: Callback for motion mask topic
- `Dispatcher._on_object_mask_command`: Callback for object mask topic
- `Dispatcher._on_zone_command`: Callback for zone topic

### `frigate/comms/embeddings_updater.py`

- `EmbeddingsResponder.check_for_request`
- `EmbeddingsResponder.stop`
- `EmbeddingsRequestor.send_data`: Sends data and then waits for reply
- `EmbeddingsRequestor.stop`

### `frigate/comms/event_metadata_updater.py`

- `EventMetadataPublisher.publish`
- `EventMetadataSubscriber._return_object`

### `frigate/comms/events_updater.py`

- `EventUpdatePublisher.publish`
- `EventEndPublisher.publish`

### `frigate/comms/inter_process.py`

- `InterProcessCommunicator.publish`: There is no communication back to the processes
- `InterProcessCommunicator.subscribe`
- `InterProcessCommunicator.start`
- `InterProcessCommunicator.read`
- `InterProcessCommunicator.stop`
- `InterProcessRequestor.send_data`: Sends data and then waits for reply
- `InterProcessRequestor.stop`

### `frigate/comms/mqtt.py`

- `MqttClient.subscribe`: Wrapper for allowing dispatcher to subscribe
- `MqttClient.attach_dispatcher`: Take Dispatcher's command surface and snapshot API
- `MqttClient.start`: Start the MQTT worker after all receiver wiring is complete
- `MqttClient.publish`: Wrapper for publishing when client is in valid state
- `MqttClient.stop`
- `MqttClient._notifications_enabled_in_config`: Whether notifications are configured globally...
- `MqttClient._publish_retained_state`: Publish retained MQTT state after a successful subscribe
- `MqttClient._create_client`: Build a fresh paho client for a single connect attempt
- `MqttClient._start_worker`
- `MqttClient._worker_main`: Run the worker loop
- `MqttClient._publish_offline_availability`: Announce that MQTT is going away after a worker crash
- `MqttClient._wake_worker`
- `MqttClient._loop_client`: Drive Paho without select()'s limit on socket file descriptors
- `MqttClient._mqtt_loop_worker`
- `MqttClient._connect_client`: Create and connect a new client instance owned by the worker thread
- `MqttClient._cleanup_client`: Drop session-specific state and release the current paho client
- `MqttClient._schedule_reconnect`: Tear down the current session and arm the next reconnect attempt
- `MqttClient._requeue_inflight_retained`: Rebuffer retained publishes paho took but the broker...
- `MqttClient._buffer_undelivered`: Handle a publish that never reached the broker
- `MqttClient._requeue_disconnected_publishes`
- `MqttClient._drain_callback_queue`
- `MqttClient._drain_publish_queue`: Publish queued work only after the session is fully subscribed
- `MqttClient._flush_pending_retained`: Replay the latest retained state once the broker session...
- `MqttClient._publish_direct`: Publish a queued message from the worker thread's serialized context
- `MqttClient._handle_publish_event`: Drop the replay copy once the broker has acknowledged the...
- `MqttClient._wait_for_publish`: Pump the loop until a shutdown-critical publish is acknowledged
- `MqttClient._queue_retained`: Store the last retained value per topic for replay after reconnect
- `MqttClient._handle_connect_event`: Begin a new session by subscribing before any replay is...
- `MqttClient._handle_connect_failure`: Record a failed connect attempt and transition into...
- `MqttClient._handle_disconnect_event`: Handle broker disconnects idempotently from the worker...
- `MqttClient._handle_subscribe_event`: Mark the session ready after SUBACK, then replay...
- `MqttClient._handle_inbound_message`: Forward supported command topics into Dispatcher semantics
- `MqttClient._is_supported_command_topic`: Filter the wildcard subscription down to...
- `MqttClient._strip_topic_prefix`
- `MqttClient._is_success_reason_code`
- `MqttClient._reason_code_name`
- `MqttClient._on_connect`: Handle broker connect notifications from paho
- `MqttClient._on_disconnect`: Handle broker disconnect notifications from paho
- `MqttClient._on_subscribe`: Handle subscribe acknowledgements from paho
- `MqttClient._on_publish`: Handle publish acknowledgements from paho
- `MqttClient._on_message`: Queue inbound MQTT messages for processing in the worker loop

### `frigate/comms/object_detector_signaler.py`

- `ZmqProxyRunner.run`: Run the proxy
- `DetectorProxy.stop`
- `ObjectDetectorPublisher.publish`: Publish message
- `ObjectDetectorPublisher.stop`
- `ObjectDetectorSubscriber.check_for_update`: Returns message or None if no update
- `ObjectDetectorSubscriber.stop`

### `frigate/comms/recordings_updater.py`

- `RecordingsDataPublisher.publish`
- `RecordingsDataSubscriber._return_object`

### `frigate/comms/review_updater.py`

- `ReviewDataPublisher.publish`

### `frigate/comms/runtime_state.py`

- `RuntimeStatePersistence.load`: Return {camera: {topic: bool}} or {} if missing/corrupt
- `RuntimeStatePersistence.set`: Persist a single (camera, topic, value)
- `RuntimeStatePersistence.clear_all`: Wipe every stored runtime override
- `RuntimeStatePersistence.clear_camera`: Drop every stored override for a single camera
- `RuntimeStatePersistence.clear_for_yaml_keys`: Remove stored entries whose YAML key was just...
- `RuntimeStatePersistence._read_locked`: Read the JSON file while the FileLock is held
- `RuntimeStatePersistence._write_locked`: Atomically write the JSON file while the FileLock is held

### `frigate/comms/webpush.py`

- `validate_push_endpoint`: Return a reason the endpoint is unusable, or None when it is valid
- `_NoRedirectSession.request`
- `_vapid_audience`
- `_build_web_pushers`: Build pushers for a user's stored subscriptions, skipping unusable ones
- `WebPushClient.subscribe`: Wrapper for allowing dispatcher to subscribe
- `WebPushClient.start`
- `WebPushClient.check_registrations`
- `WebPushClient.cleanup_registrations`
- `WebPushClient.suspend_notifications`: Suspend notifications for a specific camera
- `WebPushClient.unsuspend_notifications`: Unsuspend notifications for a specific camera
- `WebPushClient.is_camera_suspended`
- `WebPushClient.set_suspension_broadcaster`: Register the callback used to broadcast suspension...
- `WebPushClient._process_suspensions`
- `WebPushClient._clear_expired_suspensions`: Reset and broadcast cameras whose suspension...
- `WebPushClient.publish`: Wrapper for publishing when client is in valid state
- `WebPushClient.send_push_notification`
- `WebPushClient._process_notifications`
- `WebPushClient._refresh_user_cameras`: Rebuild the user-to-cameras access cache from the database
- `WebPushClient._user_has_camera_access`: Check if a user has access to a specific camera based...
- `WebPushClient._within_cooldown`
- `WebPushClient.send_notification_test`
- `WebPushClient.send_alert`
- `WebPushClient.send_trigger`
- `WebPushClient.send_camera_monitoring`
- `WebPushClient.stop`

### `frigate/comms/ws.py`

- `_check_ws_authorization`: Check if a WebSocket message is authorized
- `_collect_zone_names`: Return the set of all zone names defined across cameras
- `_parse_json_payload`: Return payload parsed as JSON if it is a string, else as-is
- `_scope_job_entry_to_allowed`: Filter a single job_state entry to the recipient's allowed cameras
- `_extract_payload_camera`: Walk the dotted path through a (possibly JSON-encoded) payload
- `_classify_outbound`: Classify an outbound topic into (kind, extra)
- `_ws_role_header`: Return the HTTP_REMOTE_ROLE header value, if any
- `_ws_valid_roles`: Return the list of recognized roles for this connection
- `_ws_is_unrestricted`: True when the connection has unrestricted camera access
- `_ws_allowed_cameras`: Return the union of cameras this connection may access across its roles
- `_wrap_envelope`: Re-serialize a (topic, payload) message after payload reshaping
- `_materialize_for_ws`: Return the JSON string to deliver to ``ws``, or None to skip it
- `WebSocket.opened`: Set a send timeout on the socket and start this client's writer thread
- `WebSocket.send`: Queue a message for this client's writer thread
- `WebSocket._drain_send_queue`
- `WebSocket._abort`
- `WebSocket.closed`: Signal the writer thread to exit
- `WebSocket.unhandled_error`: Handles the unfriendly socket closures on the server side without...
- `WebSocketClient.subscribe`
- `WebSocketClient.start`: Start the websocket client
- `WebSocketClient.publish`
- `WebSocketClient.stop`

### `frigate/comms/zmq_proxy.py`

- `ZmqProxyRunner.run`: Run the proxy
- `ZmqProxy.stop`
- `Publisher.publish`: Publish message
- `Publisher.stop`
- `Subscriber.check_for_update`: Returns message or None if no update
- `Subscriber.stop`
- `Subscriber._return_object`

## frigate/config

### `frigate/config/auth.py`

- `AuthConfig.validate_trusted_proxies`
- `AuthConfig.validate_roles`
- `AuthConfig.ensure_default_roles`

### `frigate/config/base.py`

- `FrigateBaseModel.get_nested_object`

### `frigate/config/camera/birdseye.py`

- `birdseye_modes_from_mqtt_payload`: Parse an uppercase MQTT payload into activity modes, or...
- `birdseye_modes_to_mqtt_payload`: Serialize activity modes for MQTT state topics

### `frigate/config/camera/camera.py`

- `CameraConfig.handle_friendly_name`
- `CameraConfig.frame_shape`
- `CameraConfig.frame_shape_yuv`
- `CameraConfig.ffmpeg_cmds`
- `CameraConfig.get_formatted_name`: Return the friendly name if set, otherwise return a...
- `CameraConfig.create_ffmpeg_cmds`
- `CameraConfig.recreate_ffmpeg_cmds`: Force regeneration of ffmpeg commands from current config
- `CameraConfig._build_ffmpeg_cmds`: Build ffmpeg commands from the current ffmpeg config
- `CameraConfig._get_ffmpeg_cmd`

### `frigate/config/camera/detect.py`

- `DetectConfig.validate_dimensions`

### `frigate/config/camera/ffmpeg.py`

- `FfmpegOutputArgsConfig.effective_record_sub`: Output arguments used for the record_sub role
- `FfmpegConfig.validate_path`
- `FfmpegConfig.ffmpeg_path`
- `FfmpegConfig.ffprobe_path`
- `CameraFfmpegConfig.validate_roles`

### `frigate/config/camera/genai.py`

- `GenAIConfig.validate_transcribe_provider`: Reject the transcribe role on providers that...

### `frigate/config/camera/live.py`

- `LiveTranscodeConfig.validate_unique_heights`

### `frigate/config/camera/mask.py`

- `MotionMaskConfig.get_formatted_name`: Return the friendly name if set, otherwise return a...
- `MotionMaskConfig.serialize_coordinates`
- `MotionMaskConfig.serialize_raw_coordinates`
- `ObjectMaskConfig.serialize_coordinates`
- `ObjectMaskConfig.serialize_raw_coordinates`
- `ObjectMaskConfig.get_formatted_name`: Return the friendly name if set, otherwise return a...

### `frigate/config/camera/motion.py`

- `MotionConfig.serialize_mask`
- `MotionConfig.serialize_raw_mask`

### `frigate/config/camera/objects.py`

- `FilterConfig.serialize_mask`
- `FilterConfig.serialize_raw_mask`
- `GenAIObjectConfig.validate_required_zones`
- `ObjectConfig.all_objects`
- `ObjectConfig.parse_all_objects`
- `ObjectConfig.serialize_mask`
- `ObjectConfig.serialize_raw_mask`

### `frigate/config/camera/onvif.py`

- `PtzAutotrackConfig.validate_weights`

### `frigate/config/camera/record.py`

- `RecordConfig.stream_enabled`: Whether the given record stream type should currently be recording
- `RecordConfig.effective_alert_days`: Alert retention extended to the sub stream window when...
- `RecordConfig.effective_detection_days`: Detection retention extended to the sub window when...
- `RecordConfig.event_pre_capture`
- `RecordConfig.event_post_capture`: Largest post-capture window used to fetch candidate reviews
- `RecordConfig.get_review_pre_capture`
- `RecordConfig.get_review_post_capture`

### `frigate/config/camera/review.py`

- `AlertsConfig.validate_required_zones`
- `DetectionsConfig.validate_required_zones`

### `frigate/config/camera/updater.py`

- `CameraConfigUpdateTopic.topic`
- `CameraConfigUpdatePublisher.publish_update`
- `CameraConfigUpdatePublisher.stop`
- `CameraConfigUpdateSubscriber.__update_config`
- `CameraConfigUpdateSubscriber.check_for_updates`
- `CameraConfigUpdateSubscriber.stop`

### `frigate/config/camera/zone.py`

- `ZoneConfig.color`
- `ZoneConfig.contour`
- `ZoneConfig.get_formatted_name`: Return the friendly name if set, otherwise return a formatted...
- `ZoneConfig.validate_objects`
- `ZoneConfig.validate_distances`
- `ZoneConfig.check_loitering_time_constraints`
- `ZoneConfig.generate_contour`

### `frigate/config/camera_group.py`

- `CameraGroupConfig.validate_cameras`

### `frigate/config/classification.py`

- `AudioTranscriptionConfig.coerce_model_enum`
- `SemanticSearchConfig.coerce_model_enum`

### `frigate/config/config.py`

- `_default_models`
- `_render_default_yaml`
- `verify_config_roles`: Verify that roles are setup in the config correctly
- `apply_live_transcode_streams`: Fold a camera's transcoded streams into its live stream list
- `verify_valid_live_stream_names`: Verify that a restream exists to use for live view
- `verify_record_output_args_segment_time`: Verify that a recording role's output args segment...
- `verify_recording_segments_setup_with_reasonable_time`: Verify that recording segments are...
- `verify_zone_objects_are_tracked`: Verify that user has not entered zone objects that are not...
- `verify_required_zones_exist`
- `verify_profile_overrides_match_base`: Verify that profile zone and mask IDs reference entries...
- `verify_autotrack_zones`: Verify that required_zones are specified when autotracking is enabled
- `verify_motion_and_detect`: Verify that motion detection is not disabled and object detection...
- `verify_objects_track`: Verify that a user has not specified an object to track that is not...
- `verify_lpr_and_face`: Verify that lpr and face are enabled at the global level if enabled...
- `FrigateConfig.plus_api`
- `FrigateConfig.all_attributes`: Every attribute label across all configured models
- `FrigateConfig.all_attribute_logos`: Every logo attribute label across all configured models
- `FrigateConfig.all_attributes_map`: Object label to attribute labels, merged across all...
- `FrigateConfig.all_labels`: Every object label across all configured models
- `FrigateConfig.primary_model`: The model used when no specific camera is in play
- `FrigateConfig.model_for_camera`: Get the detection model a camera runs on
- `FrigateConfig.drop_camera_model`: Forget the cached model for a camera removed at runtime
- `FrigateConfig.devices_for_model`: Get the parsed hardware devices a model runs on
- `FrigateConfig._load_model`: Apply detector specific defaults to a model and load its weights...
- `FrigateConfig._load_models`: Validate the configured models and load each one
- `FrigateConfig._consolidate_duplicate_models`: Fold models that load the same model file into...
- `FrigateConfig._resolve_camera_model`: Resolve which model a camera runs on
- `FrigateConfig.post_validation`
- `FrigateConfig.ensure_zones_and_cameras_have_different_names`
- `FrigateConfig.load`: Loads the Frigate config file, runs migrations, and creates the...
- `FrigateConfig.parse`
- `FrigateConfig.parse_yaml`
- `FrigateConfig.parse_object`

### `frigate/config/holder.py`

- `ConfigHolder.config`: The config as of the most recent successful save
- `ConfigHolder.subscribe`: Call listener on the saving thread with each config installed later
- `ConfigHolder.set`: Install a freshly parsed config as the current one

### `frigate/config/logger.py`

- `LoggerConfig.post_validation`

### `frigate/config/mqtt.py`

- `MqttConfig.user_requires_pass`
- `MqttConfig.tls_insecure_requires_tls`: Reject TLS verification settings without TLS when MQTT...

### `frigate/config/network.py`

- `ListenConfig.validate_listen`
- `ListenConfig.internal_port`
- `ListenConfig.external_port`
- `ListenConfig.validate_distinct_ports`

### `frigate/config/profile_manager.py`

- `ProfileManager._snapshot_base_configs`: Snapshot each camera's current section configs,...
- `ProfileManager.update_config`: Update config reference after config/set replaces the...
- `ProfileManager._validate_profile_name`: Return an error message if the name is not a defined...
- `ProfileManager._apply_to_config`: Reset every camera to base, then apply the named profile on top
- `ProfileManager.apply_profile_to_config`: Apply a profile to the in-memory config, without...
- `ProfileManager._persisted_profile_to_restore`: Return the persisted profile name, if it still...
- `ProfileManager.restore_persisted_profile_to_config`: Restore the persisted profile into the...
- `ProfileManager.restore_persisted_profile`: Re-activate the persisted profile once subscribers...
- `ProfileManager.activate_profile`: Activate a profile by name, or deactivate if None
- `ProfileManager._reset_to_base`: Reset all cameras to their base (no-profile) config
- `ProfileManager._apply_profile_overrides`: Apply profile overrides for all cameras that have...
- `ProfileManager._publish_updates`: Publish ZMQ config updates only for sections that changed
- `ProfileManager._persist_active_profile`: Persist the active profile state to disk as JSON
- `ProfileManager._load_persisted_data`: Load the full persisted profile data from disk
- `ProfileManager.load_persisted_profile`: Load the persisted active profile name from disk
- `ProfileManager.get_base_configs_for_api`: Return base (pre-profile) section configs for a camera
- `ProfileManager.get_available_profiles`: Get list of all profile definitions from the...
- `ProfileManager.get_profile_info`: Get profile state info for API responses

### `frigate/config/proxy.py`

- `ProxyConfig.normalize_deny_sentinel`
- `ProxyConfig.validate_separator_length`

## frigate/data_processing

### `frigate/data_processing/common/audio_transcription/model.py`

- `AudioTranscriptionModelRunner.__download_models`

### `frigate/data_processing/common/face/detector.py`

- `landmark_fit_error`: Mean distance in template pixels once landmarks are fit to the template
- `FaceDetector.__download_models`
- `FaceDetector.__build_detector`
- `FaceDetector.is_ready`: Whether both the detection and landmark models are loaded
- `FaceDetector.__init_landmark_detector`
- `FaceDetector.detect`: Detect the largest face in the input image
- `FaceDetector.get_face_landmarks`: Get the alignment landmarks for an image that is already a...
- `FaceDetector.__fit_landmarks`: Derive the 5 alignment landmarks from the 68 point landmark model

### `frigate/data_processing/common/face/recognizer.py`

- `FaceRecognizer.build`: Build face recognition model
- `FaceRecognizer.clear`: Clear current built model
- `FaceRecognizer.classify`
- `FaceRecognizer.align_face`: Warp a face onto the template the embedding model was trained on
- `FaceRecognizer.get_blur_confidence_reduction`: Calculates the reduction in confidence based...
- `build_class_mean`: Build a class-mean embedding with two-layer outlier protection
- `similarity_to_confidence`: Default sigmoid function to map cosine similarity to confidence
- `FaceNetRecognizer.clear`
- `FaceNetRecognizer.run_build_task`
- `FaceNetRecognizer.build`
- `FaceNetRecognizer.classify`
- `ArcFaceRecognizer.clear`
- `ArcFaceRecognizer.run_build_task`
- `ArcFaceRecognizer.build`
- `ArcFaceRecognizer.classify`

### `frigate/data_processing/common/license_plate/mixin.py`

- `LicensePlateProcessingMixin._detect`: Detect possible areas of text in the input image by...
- `LicensePlateProcessingMixin._classify`: Classify the orientation or category of each detected...
- `LicensePlateProcessingMixin._recognize`: Recognize the characters on the detected license...
- `LicensePlateProcessingMixin._process_license_plate`: Complete pipeline for detecting,...
- `LicensePlateProcessingMixin._resize_image`: Resize the input image while maintaining the...
- `LicensePlateProcessingMixin._normalize_image`: Normalize the input image by subtracting the...
- `LicensePlateProcessingMixin._merge_nearby_boxes`: Merge bounding boxes that are likely part...
- `LicensePlateProcessingMixin._boxes_from_bitmap`: Process the binary mask to extract bounding...
- `LicensePlateProcessingMixin._get_min_boxes`: Calculate the minimum bounding box (rotated...
- `LicensePlateProcessingMixin._box_score`: Calculate the average score within the bounding box...
- `LicensePlateProcessingMixin._expand_box`: Expand a polygonal shape slightly by a factor...
- `LicensePlateProcessingMixin._filter_polygon`: Filter a set of polygons to include only valid...
- `LicensePlateProcessingMixin._is_valid_polygon`: Check if a polygon is valid, meaning it fits...
- `LicensePlateProcessingMixin._clockwise_order`: Arrange the points of a polygon in order:...
- `LicensePlateProcessingMixin._sort_boxes`: Sort polygons based on their position in the image
- `LicensePlateProcessingMixin._zero_pad`: Apply zero-padding to an image, ensuring its...
- `LicensePlateProcessingMixin._preprocess_classification_image`: Preprocess a single image for...
- `LicensePlateProcessingMixin._process_classification_output`: Process the classification model...
- `LicensePlateProcessingMixin._preprocess_recognition_image`: Preprocess an image for...
- `LicensePlateProcessingMixin._crop_license_plate`: Crop the license plate from the image using...
- `LicensePlateProcessingMixin._detect_license_plate`: Use a lightweight YOLOv9 model to detect...
- `LicensePlateProcessingMixin._get_cluster_rep`: Cluster plate variants and select the...
- `LicensePlateProcessingMixin._passes_plate_filters`: Check a plate against the configured...
- `LicensePlateProcessingMixin._generate_plate_event`: Generate a unique ID for a plate event...
- `LicensePlateProcessingMixin.lpr_process`: Look for license plates in image
- `LicensePlateProcessingMixin.handle_request`
- `LicensePlateProcessingMixin.lpr_expire`

### `frigate/data_processing/post/api.py`

- `PostProcessorApi.process_data`: Processes the data of data type
- `PostProcessorApi.handle_request`: Handle metadata requests
- `PostProcessorApi.update_config`: Handle a config change notification

### `frigate/data_processing/post/audio_transcription.py`

- `AudioTranscriptionPostProcessor.__build_recognizer`
- `AudioTranscriptionPostProcessor.process_data`: Transcribe audio from a recording
- `AudioTranscriptionPostProcessor.__transcribe_audio`: Transcribe WAV audio data with the...
- `AudioTranscriptionPostProcessor.__transcribe_audio_genai`: Hand the WAV bytes to the GenAI...
- `AudioTranscriptionPostProcessor.__transcribe_audio_whisper`: Transcribe WAV audio data using...
- `AudioTranscriptionPostProcessor._transcription_wrapper`: Wrapper to run transcription and...
- `AudioTranscriptionPostProcessor.handle_request`

### `frigate/data_processing/post/license_plate.py`

- `LicensePlatePostProcessor.update_config`: Update LPR config at runtime
- `LicensePlatePostProcessor.process_data`: Look for license plates in recording stream image...
- `LicensePlatePostProcessor.handle_request`

### `frigate/data_processing/post/object_descriptions.py`

- `ObjectDescriptionProcessor.__handle_frame_update`: Handle an update to a frame for an object
- `ObjectDescriptionProcessor.__handle_frame_finalize`: Handle the finalization of a frame
- `ObjectDescriptionProcessor.__regenerate_description`: Regenerate the description for an event
- `ObjectDescriptionProcessor.process_data`: Process a frame update
- `ObjectDescriptionProcessor.handle_request`: Handle a request
- `ObjectDescriptionProcessor.cleanup_event`: Clean up tracked event data to prevent memory leaks
- `ObjectDescriptionProcessor._read_and_crop_snapshot`: Read, decode, and crop the snapshot image
- `ObjectDescriptionProcessor._process_genai_description`
- `ObjectDescriptionProcessor._save_debug_thumbnails`: Write the tracked thumbnails for an event...
- `ObjectDescriptionProcessor._genai_embed_description`: Embed the description for an event

### `frigate/data_processing/post/review_annotations.py`

- `describe_position`: Name a normalized frame position in plain terms
- `describe_heading`: Name a direction of travel in frame terms
- `event_name`: Name an object for the notes, e.g
- `describe_classification_change`: Phrase a state classification change, e.g
- `path_legs`: Split a trajectory into runs of travel in a consistent direction
- `path_points`: Flatten path_data into (x, y, timestamp) tuples, or [] if malformed
- `leg_start_time`: When a leg's movement actually began
- `leg_heading`
- `leg_phrase`: Describe the start of a leg, e.g
- `path_moments`: Key moments in one trajectory as (timestamp, phrase)
- `build_timeline`: All annotated moments across every event, in time order
- `annotations_by_frame`: Bucket timeline moments onto the frame that follows each one
- `get_tracked_events`: Load the tracked objects behind a review item's detections
- `get_state_changes`: Stationary/active changes the timeline recorded for these objects
- `build_frame_captions`: A caption for each sampled frame, in frame order

### `frigate/data_processing/post/review_descriptions.py`

- `ReviewDescriptionProcessor.calculate_frame_count`: Calculate optimal number of frames based...
- `ReviewDescriptionProcessor.process_data`
- `ReviewDescriptionProcessor._describe_finished_review`: Gather frames for a finished review...
- `ReviewDescriptionProcessor.handle_request`
- `ReviewDescriptionProcessor.regenerate_description`: Re-run a finished review item through the...
- `ReviewDescriptionProcessor.start_analysis`: Kick off description generation for a review item...
- `ReviewDescriptionProcessor.save_debug_recording_frames`: Write the recording frames sent to...
- `ReviewDescriptionProcessor.get_cache_frames`: Preview frame paths paired with the time each...
- `ReviewDescriptionProcessor.get_recording_frames`: Get frames from recordings paired with the...
- `ReviewDescriptionProcessor.get_preview_frames_as_bytes`: Get preview frames and convert them...
- `get_recording_buffer_extension`: Seconds of padding to add to each side of a review item when...
- `sorted_classification_state_changes`: A review item's state classification changes in time order
- `format_classification_state_changes`: Phrase state classification changes with their timing...
- `get_named_objects`: Get the label and sub label of each named tracked object in a review...
- `run_analysis`

### `frigate/data_processing/post/semantic_trigger.py`

- `SemanticTriggerProcessor.process_data`
- `SemanticTriggerProcessor.handle_request`
- `SemanticTriggerProcessor.expire_object`

### `frigate/data_processing/real_time/api.py`

- `RealTimeProcessorApi.process_frame`: Processes the frame with object data
- `RealTimeProcessorApi.handle_request`: Handle metadata requests
- `RealTimeProcessorApi.expire_object`: Handle objects that are no longer detected
- `RealTimeProcessorApi.update_config`: Handle a config change notification
- `RealTimeProcessorApi.drain_results`: Return pending results that need IPC side-effects
- `RealTimeProcessorApi.shutdown`: Stop any background work and release resources
- `DeferredRealtimeProcessorApi._drain_loop`: Worker thread main loop : drains the task queue...
- `DeferredRealtimeProcessorApi._enqueue_task`: Enqueue a task for the worker
- `DeferredRealtimeProcessorApi._enqueue_request`: Enqueue a request and block until the worker...
- `DeferredRealtimeProcessorApi._emit_result`: Called by the worker thread to stage a result for...
- `DeferredRealtimeProcessorApi.drain_results`: Called by the maintainer on the main thread to...
- `DeferredRealtimeProcessorApi.shutdown`: Signal the worker to stop and wait for it to finish
- `DeferredRealtimeProcessorApi._process_task`: Process a single task on the worker thread

### `frigate/data_processing/real_time/audio_transcription.py`

- `AudioTranscriptionRealTimeProcessor.__build_recognizer`
- `AudioTranscriptionRealTimeProcessor.__process_audio_stream`
- `AudioTranscriptionRealTimeProcessor.__process_audio_genai`: Transcribe a sliding overlapped...
- `AudioTranscriptionRealTimeProcessor.__end_genai_utterance`: Close out the current utterance...
- `AudioTranscriptionRealTimeProcessor.process_frame`
- `AudioTranscriptionRealTimeProcessor.process_audio`
- `AudioTranscriptionRealTimeProcessor.run`: Run method for the transcription thread to process...
- `AudioTranscriptionRealTimeProcessor.clear_audio_queue`
- `AudioTranscriptionRealTimeProcessor.reset`
- `AudioTranscriptionRealTimeProcessor.check_unload_model`
- `AudioTranscriptionRealTimeProcessor.stop`: Stop the transcription thread and clean up
- `AudioTranscriptionRealTimeProcessor.handle_request`
- `AudioTranscriptionRealTimeProcessor.expire_object`

### `frigate/data_processing/real_time/bird.py`

- `BirdRealTimeProcessor.__download_models`
- `BirdRealTimeProcessor.__build_detector`
- `BirdRealTimeProcessor.process_frame`
- `BirdRealTimeProcessor.update_config`: Update bird classification config at runtime
- `BirdRealTimeProcessor.handle_request`
- `BirdRealTimeProcessor.expire_object`

### `frigate/data_processing/real_time/custom_classification.py`

- `CustomStateClassificationProcessor.__build_detector`
- `CustomStateClassificationProcessor._forget_unknown_states`: Drop verified states that are not...
- `CustomStateClassificationProcessor.__update_metrics`
- `CustomStateClassificationProcessor._should_save_image`: Determine if we should save the image...
- `CustomStateClassificationProcessor.verify_state_change`: Verify state change requires 3...
- `CustomStateClassificationProcessor.process_frame`
- `CustomStateClassificationProcessor._process_task`
- `CustomStateClassificationProcessor._classify_state`
- `CustomStateClassificationProcessor.handle_request`
- `CustomStateClassificationProcessor.expire_object`
- `CustomObjectClassificationProcessor.__build_detector`
- `CustomObjectClassificationProcessor.__update_metrics`
- `CustomObjectClassificationProcessor.get_weighted_score`: Determine weighted score based on...
- `CustomObjectClassificationProcessor.process_frame`
- `CustomObjectClassificationProcessor._process_task`
- `CustomObjectClassificationProcessor._classify_object`
- `CustomObjectClassificationProcessor.handle_request`
- `CustomObjectClassificationProcessor.expire_object`
- `write_classification_attempt`

### `frigate/data_processing/real_time/face.py`

- `FaceRealTimeProcessor.update_config`: Update face recognition config at runtime
- `FaceRealTimeProcessor.__update_metrics`
- `FaceRealTimeProcessor.process_frame`: Look for faces in image
- `FaceRealTimeProcessor.handle_request`
- `FaceRealTimeProcessor.expire_object`
- `FaceRealTimeProcessor.weighted_average`: Calculates a robust weighted average, capping the...
- `FaceRealTimeProcessor.write_face_attempt`

### `frigate/data_processing/real_time/license_plate.py`

- `LicensePlateRealTimeProcessor.update_config`: Update LPR config at runtime
- `LicensePlateRealTimeProcessor.process_frame`: Look for license plates in image
- `LicensePlateRealTimeProcessor.handle_request`
- `LicensePlateRealTimeProcessor.expire_object`: Expire lpr objects

### `frigate/data_processing/real_time/whisper_online.py`

- `load_audio`
- `load_audio_chunk`
- `ASRBase.load_model`
- `ASRBase.transcribe`
- `ASRBase.use_vad`
- `WhisperTimestampedASR.load_model`
- `WhisperTimestampedASR.transcribe`
- `WhisperTimestampedASR.ts_words`
- `WhisperTimestampedASR.segments_end_ts`
- `WhisperTimestampedASR.use_vad`
- `WhisperTimestampedASR.set_translate_task`
- `FasterWhisperASR.load_model`
- `FasterWhisperASR.transcribe`
- `FasterWhisperASR.ts_words`
- `FasterWhisperASR.segments_end_ts`
- `FasterWhisperASR.use_vad`
- `FasterWhisperASR.set_translate_task`
- `MLXWhisper.load_model`: Loads the MLX-compatible Whisper model
- `MLXWhisper.translate_model_name`: Translates a given model name to its corresponding...
- `MLXWhisper.transcribe`
- `MLXWhisper.ts_words`: Extract timestamped words from transcription segments and skips...
- `MLXWhisper.segments_end_ts`
- `MLXWhisper.use_vad`
- `MLXWhisper.set_translate_task`
- `OpenaiApiASR.load_model`
- `OpenaiApiASR.ts_words`
- `OpenaiApiASR.segments_end_ts`
- `OpenaiApiASR.transcribe`
- `OpenaiApiASR.use_vad`
- `OpenaiApiASR.set_translate_task`
- `HypothesisBuffer.insert`
- `HypothesisBuffer.flush`
- `HypothesisBuffer.pop_commited`
- `HypothesisBuffer.complete`
- `OnlineASRProcessor.init`: run this when starting or restarting processing
- `OnlineASRProcessor.insert_audio_chunk`
- `OnlineASRProcessor.prompt`: Returns a tuple: (prompt, context), where "prompt" is a...
- `OnlineASRProcessor.process_iter`: Runs on the current audio buffer
- `OnlineASRProcessor.chunk_completed_sentence`
- `OnlineASRProcessor.chunk_completed_segment`
- `OnlineASRProcessor.chunk_at`: trims the hypothesis and audio buffer at "time"
- `OnlineASRProcessor.words_to_sentences`: Uses self.tokenizer for sentence segmentation of words
- `OnlineASRProcessor.finish`: Flush the incomplete text when the whole processing ends
- `OnlineASRProcessor.to_flush`
- `VACOnlineASRProcessor.init`
- `VACOnlineASRProcessor.clear_buffer`
- `VACOnlineASRProcessor.insert_audio_chunk`
- `VACOnlineASRProcessor.process_iter`
- `VACOnlineASRProcessor.finish`
- `create_tokenizer`: returns an object that has split function that works like the one of...
- `add_shared_args`: shared args for simulation (this entry point) and server parser:...
- `asr_factory`: Creates and configures an ASR and ASR Online instance based on the...
- `set_logging`

## frigate/db

### `frigate/db/sqlitevecq.py`

- `SqliteVecQueueDatabase._connect`
- `SqliteVecQueueDatabase._load_vec_extension`
- `SqliteVecQueueDatabase._register_regexp`
- `SqliteVecQueueDatabase.execute_write`: Run a write and wait for it, so that failures are...
- `SqliteVecQueueDatabase._table_exists`
- `SqliteVecQueueDatabase._delete_embeddings`: Delete embeddings for the given events, if the...
- `SqliteVecQueueDatabase.delete_embeddings_thumbnail`
- `SqliteVecQueueDatabase.delete_embeddings_description`
- `SqliteVecQueueDatabase._restore_vec_info_table`: Recreate the _info shadow table a legacy...
- `SqliteVecQueueDatabase.drop_embeddings_tables`
- `SqliteVecQueueDatabase.create_embeddings_tables`: Create vec0 virtual table for embeddings
- `SqliteVecQueueDatabase.upsert_embeddings`: Write embeddings for the given event ids,...

## frigate/detectors

### `frigate/detectors/__init__.py`

- `create_detector`

### `frigate/detectors/detection_api.py`

- `DetectionApi.detect_raw`
- `DetectionApi.ensure_dependencies`: Download and install this detector's runtime if it is not...
- `DetectionApi.activate_dependencies`: Make the installed runtime importable in the current process
- `DetectionApi.calculate_grids_strides`

### `frigate/detectors/detection_runners.py`

- `record_loaded_device`: Record the device a model loaded on, for the enrichment stats
- `snapshot_loaded_devices`: A copy that is safe to iterate while other threads load models
- `get_lighter_ane_devices`: Get the Neural Engine devices lighter's provider offers, registering...
- `get_migraphx_devices`: Get the AMD GPU devices the MIGraphX provider offers, registering it...
- `is_arm64_platform`: Check if we're running on an ARM platform
- `get_ort_session_options`: Get ONNX Runtime session options with appropriate settings
- `get_openvino_available_devices`: Get available OpenVINO devices without using ONNX Runtime
- `is_openvino_gpu_npu_available`: Check if OpenVINO GPU or NPU devices are available
- `BaseModelRunner.get_input_names`: Get input names for the model
- `BaseModelRunner.get_input_width`: Get the input width of the model
- `BaseModelRunner.run`: Run inference with the model
- `BaseModelRunner.device_name`: Short label of the device the model actually loaded on
- `ONNXModelRunner.is_migraphx_complex_model`
- `ONNXModelRunner.is_concurrent_model`: Check if model requires thread locking for concurrent...
- `ONNXModelRunner.get_input_names`
- `ONNXModelRunner.get_input_width`: Get the input width of the model
- `ONNXModelRunner.run`
- `ONNXModelRunner.device_name`
- `CudaGraphRunner.is_model_supported`
- `CudaGraphRunner.get_input_names`: Get input names for the model
- `CudaGraphRunner.get_input_width`: Get the input width of the model
- `CudaGraphRunner._prepare`: Bind CUDA buffers and warm the session up with capture disabled
- `CudaGraphRunner.run`
- `CudaGraphRunner.device_name`
- `OpenVINOModelRunner.is_complex_model`
- `OpenVINOModelRunner.is_model_npu_supported`
- `OpenVINOModelRunner.is_detection_model`
- `OpenVINOModelRunner.device_name`
- `OpenVINOModelRunner.get_input_names`: Get input names for the model
- `OpenVINOModelRunner.get_input_width`: Get the input width of the model
- `OpenVINOModelRunner.run`: Run inference with the model
- `RKNNModelRunner._load_model`: Load the RKNN model
- `RKNNModelRunner.device_name`
- `RKNNModelRunner.get_input_names`: Get input names for the model
- `RKNNModelRunner.get_input_width`: Get the input width of the model
- `RKNNModelRunner.run`: Run inference with the RKNN model
- `_record_runner`: Record the device a freshly loaded runner ended up on
- `get_optimized_runner`: Get an optimized runner for the hardware

### `frigate/detectors/detector_config.py`

- `_rate_limited_message`: Explain a rate limited Frigate+ model download, with the wait if known
- `ModelConfig.merged_labelmap`
- `ModelConfig.colormap`
- `ModelConfig.non_logo_attributes`
- `ModelConfig.all_attributes`
- `ModelConfig.all_attribute_logos`
- `ModelConfig.model_hash`
- `ModelConfig.plus_id`: The Frigate+ model id, once a plus:// path has been resolved
- `ModelConfig.check_and_load_plus_model`
- `ModelConfig.compute_model_hash`
- `ModelConfig.create_colormap`: Get a list of colors for enabled labels that aren't attributes

### `frigate/detectors/detector_types.py`

- `_discriminator_value`: Read the Literal value of a detector config class' type field

### `frigate/detectors/detector_utils.py`

- `TFLiteDetectionModel._generate_anchors_and_strides`
- `TFLiteDetectionModel.pre_process`
- `TFLiteDetectionModel.detect_raw`: Run the model on a frame
- `TFLiteDetectionModel._post_process_yolo`
- `TFLiteDetectionModel._post_process_ssd`
- `tflite_load_delegate_interpreter`

### `frigate/detectors/device.py`

- `DeviceSpec.shareable`: Whether this device may be listed more than once
- `parse_device`: Parse a device string into its detector type and detector specific...
- `build_detector_config`: Build the detector config a device string describes
- `runner_names`: Build a unique name for each device, since a shareable device may repeat

### `frigate/detectors/hardware.py`

- `_read`: Read a small file, returning None if it cannot be read
- `_is_shareable`: Whether a detector lets the same device run more than one process
- `_hardware`
- `detect_coral_pci`: Find PCIe and M.2 Coral accelerators, which register as apex devices
- `detect_coral_usb`: Find USB Coral accelerators by their USB vendor and product ids
- `_drm_devices`: PCI addresses of DRM devices bound to one of the given drivers
- `detect_intel_gpu`: Find Intel GPUs through their DRM driver
- `detect_intel_npu`: Find Intel NPUs, which register as accel devices bound to intel_vpu
- `detect_amd_gpu`: Find AMD GPUs through their DRM driver
- `detect_nvidia_gpu`: Find discrete Nvidia GPUs through the nvidia driver's proc entries
- `detect_jetson`: Find an Nvidia Jetson, whose integrated GPU runs through tensorrt
- `_dev_units`: Build units from device nodes matching a glob
- `detect_hailo`: Find Hailo accelerators by their device nodes
- `detect_memryx`: Find MemryX accelerators by their device nodes
- `detect_deepx`: Find DEEPX NPUs by their device nodes
- `detect_axelera`: Find Axelera Metis accelerators by their device nodes
- `detect_rockchip`: Find a Rockchip NPU by reading the SoC from the device tree
- `detect_axengine`: Find an AXERA accelerator by its control device node
- `detect_synaptics`: Find a Synaptics NPU by its device node
- `detect_lighter_ane`: Find a Mac's Neural Engine by the provider library lighter's device...
- `detect_cpu`: The CPU, which is always available
- `HardwareProber.probe`: Get the detection hardware attached to this system

### `frigate/detectors/plugins/axelera.py`

- `is_url`: Return True for http(s) URLs
- `_extract_model_zip`: Unpack a compiled-model zip into ``dest_dir`` (caller wipes it first)
- `_resolve_model_json`: Resolve ``path`` (a .zip of the compiled output) to its ``model.json``
- `_find_model_json`: Locate the runtime's model.json under an extracted model zip
- `_nms_per_class`: Per-class greedy NMS via cv2.dnn.NMSBoxes (C++, GIL-free)
- `_read_model_manifest`: Read the compiled model's manifest (geometry + dequantize params)
- `_AxeleraRuntimeInference.submit`: Queue one frame for inference, owned by `connection_id`
- `_AxeleraRuntimeInference._ensure_threads`
- `_AxeleraRuntimeInference.collect`: Return (connection_id, rows) for the next completed inference
- `_AxeleraRuntimeInference.stop`: Stop the workers, release the Metis device
- `_AxeleraRuntimeInference._push_result`: Deliver one completion, applying backpressure instead...
- `_AxeleraRuntimeInference._producer`: Resize + quantize + run(); hand raw outputs to the decoder
- `_AxeleraRuntimeInference._consumer`: Decode the raw int8 heads (dequant + onnx + NMS) to...
- `_AxeleraRuntimeInference._preprocess`: Resize the source (H, W, 3) into the model input and...
- `_AxeleraRuntimeInference._decode`: Dequantize heads + postprocess graph + conf threshold +...
- `AxeleraDetector.send_input`: Preprocess (if needed) and send a frame to the Metis runtime
- `AxeleraDetector.receive_output`: Return (connection_id, rows) for the next completed inference
- `AxeleraDetector.shutdown`: Gracefully shut down the runtime and release the Metis device
- `AxeleraDetector.detect_raw`: Synchronous path unused: axelera uses the async detector contract
- `_ensure_runtime_enumeration_tools`: Provide minimal lspci/lsmod stand-ins when the image...
- `_point_runtime_at_installed_firmware`: Export the firmware paths the runtime's native library...

### `frigate/detectors/plugins/axengine.py`

- `Axengine.parse_model_input`
- `Axengine.download_model`
- `Axengine.detect_raw`

### `frigate/detectors/plugins/cpu_tfl.py`

- `CpuTfl.detect_raw`

### `frigate/detectors/plugins/deepx.py`

- `resolve_device`: Resolve the NPU index from the device half of a `deepx:...` string:...
- `fill_detections`: Normalize the surviving boxes into Frigate's (20, 6) detection array
- `run_nms`: Return the indices surviving NMS, in descending score order
- `class_count`: Highest label id plus one, which bounds the classes even when ids...
- `_significant_dims`
- `infer_yolo_layout`: Pick the decoder from the output shapes the runtime reports
- `_infer_multipart`
- `validate_yolox_outputs`: Fail unless the shapes are YOLOX's raw (1, N, 5+C) head for this...
- `rows_with_columns`: (N, columns) rows, transposing a channel-major export first
- `reinterpret`: Read a byte column range of a uint8 record array as `dtype`
- `ppu_records`: The (N, 32) uint8 record array a PPU model emits, or None
- `PpuLayout.scale_count`
- `PpuLayout.strides`: One stride per scale, finest first, from the input width
- `read_ppu_layout`: Read the PPU head layout the compiler wrote into a .dxnn, or None...
- `_ppu_grids_from_table`
- `_ppu_output_scale`
- `_ppu_grids_from_outputs`
- `_ppu_outputs_are_anchor_based`
- `_ppu_bbox_node`
- `_proto_varint`
- `_proto_fields`
- `_onnx_nodes`
- `_upstream_concat`
- `_box_tensor_sources`
- `ppu_boxes_are_centres`: Whether the PPU's box tensor holds a centre and size rather than two...
- `ppu_grid_regression_geometry`: Pixel centre and size for a YOLOX-style grid-relative box:...
- `ppu_anchor_geometry`: Pixel centre and size for anchor-based PPU records, with the mask of...
- `decode_ppu`: Decode PPU records, leaving only NMS
- `decode_raw_anchor`: Decode an anchor-based head: (N, 5+C) rows of cx, cy, w, h,...
- `decode_raw_nms_in_head`: Decode a head that already ran NMS: (N, 6) rows of corner box, score...
- `DeepxDetectorConfig.validate_device`: Reject an unusable device at startup rather than at...
- `DeepxDetector.inspect_ppu_head`: Read the PPU head layout DX-COM writes into the model file
- `DeepxDetector.inspect_model`: Pick the decoder from what the runtime reports, failing here...
- `DeepxDetector.decode`: Decode the model output according to its type and detected layout
- `DeepxDetector.decode_yolox`: Decode YOLOX's raw head with Frigate's shared decoder
- `DeepxDetector.decode_ppu`: Decode PPU records against the head layout read from the model
- `DeepxDetector.detect_raw`: Run inference and decode the model output
- `DeepxDetector.log_layout`: Log the real tensor layout once, since a wrong decode returns empty...

### `frigate/detectors/plugins/edgetpu_tfl.py`

- `EdgeTpuTfl.detect_raw`

### `frigate/detectors/plugins/hailo.py`

- `preprocess_tensor`: Resize an image with unchanged aspect ratio using padding
- `detect_hailo_arch`
- `HailoAsyncInference.callback`
- `HailoAsyncInference._create_bindings`
- `HailoAsyncInference.get_input_shape`
- `HailoAsyncInference.run`
- `HailoDetector.set_path_and_url`
- `HailoDetector.is_url`
- `HailoDetector.extract_model_name`
- `HailoDetector.download_model`
- `HailoDetector.check_and_prepare`
- `HailoDetector.detect_raw`
- `HailoDetector.preprocess`
- `HailoDetector.close`: Properly shuts down the inference engine and releases the VDevice

### `frigate/detectors/plugins/memryx.py`

- `MemryXDetector.check_and_prepare_model`
- `MemryXDetector.send_input`: Pre-process (if needed) and send frame to MemryX input queue
- `MemryXDetector.process_input`: Input callback function: wait for frames in the input queue,...
- `MemryXDetector.receive_output`: Retrieve processed results from MemryX output queue + a copy...
- `MemryXDetector.post_process_yolonas`
- `MemryXDetector.process_yolo`: Takes in class ID, confidence score, and array of [x, y, w, h]...
- `MemryXDetector.set_strides_grids`
- `MemryXDetector.sigmoid`
- `MemryXDetector.onnx_concat`
- `MemryXDetector.onnx_reshape`
- `MemryXDetector.post_process_yolox`
- `MemryXDetector.post_process_ssdlite`
- `MemryXDetector._generate_anchors`: Generate anchor points for YOLOv9 style processing
- `MemryXDetector._generate_scales`: Generate scaling factors for each detection level
- `MemryXDetector._softmax`: Efficient softmax implementation
- `MemryXDetector.dfl`: Distribution Focal Loss decoding - YOLOv9 style
- `MemryXDetector.dist2bbox`: Convert distances to bounding boxes - YOLOv9 style
- `MemryXDetector.post_process_yolo_optimized`: Custom YOLOv9 post-processing optimized for...
- `MemryXDetector.process_output`: Output callback function -- receives frames from the MX3 and...
- `MemryXDetector.set_stop_event`: Set the stop event for graceful shutdown
- `MemryXDetector.shutdown`: Gracefully shutdown the MemryX accelerator
- `MemryXDetector.detect_raw`: Removed synchronous detect_raw() function so that we only use async

### `frigate/detectors/plugins/onnx.py`

- `ONNXDetector._warmup`: Run a warmup inference to front-load one-time compilation costs
- `ONNXDetector.detect_raw`

### `frigate/detectors/plugins/openvino.py`

- `OvDetector.process_yolo`
- `OvDetector.detect_raw`

### `frigate/detectors/plugins/rknn.py`

- `Rknn.get_soc`
- `Rknn.parse_model_input`
- `Rknn.download_model`
- `Rknn.post_process_yolonas`: @param output: output of inference expected shape: [np.array(1, N,...
- `Rknn.post_process_yolox`
- `Rknn.post_process`
- `Rknn.detect_raw`

### `frigate/detectors/plugins/synaptics.py`

- `SynapDetector.detect_raw`

### `frigate/detectors/plugins/teflon_tfl.py`

- `TeflonTfl.detect_raw`

### `frigate/detectors/plugins/tensorrt.py`

- `TensorRtDetector._load_engine`
- `TensorRtDetector._binding_is_input`
- `TensorRtDetector._get_binding_dims`
- `TensorRtDetector._get_binding_dtype`
- `TensorRtDetector._execute`
- `TensorRtDetector._get_input_shape`: Get input shape of the TensorRT YOLO engine
- `TensorRtDetector._allocate_buffers`: Allocates all host/device in/out buffers required for an...
- `TensorRtDetector._do_inference`: do_inference (for TensorRT 7.0+) This function is...
- `TensorRtDetector._postprocess_yolo`: Postprocess TensorRT outputs
- `TensorRtDetector.detect_raw`

### `frigate/detectors/plugins/zmq_ipc.py`

- `ZmqIpcDetector._create_socket`
- `ZmqIpcDetector._get_model_name`: Get the model filename from the detector config
- `ZmqIpcDetector._initialize_model`: Initialize the model by checking availability and...
- `ZmqIpcDetector._check_and_transfer_model`: Check if model is available and transfer if needed...
- `ZmqIpcDetector._check_model_availability`: Check if the model is available on the detector
- `ZmqIpcDetector._send_model_data`: Send model data to the detector
- `ZmqIpcDetector._read_offload_support`: Record whether the detector applies the input...
- `ZmqIpcDetector._build_header`
- `ZmqIpcDetector._decode_response`
- `ZmqIpcDetector.detect_raw`

## frigate/embeddings

### `frigate/embeddings/__init__.py`

- `EmbeddingProcess.run`
- `EmbeddingsContext.stop`: Write the stats to disk as JSON on exit
- `EmbeddingsContext.search_thumbnail`
- `EmbeddingsContext.search_description`
- `EmbeddingsContext.register_face`
- `EmbeddingsContext.recognize_face`
- `EmbeddingsContext.get_face_ids`
- `EmbeddingsContext.reprocess_face`
- `EmbeddingsContext.clear_face_classifier`
- `EmbeddingsContext.delete_face_ids`
- `EmbeddingsContext.rename_face`
- `EmbeddingsContext.update_description`
- `EmbeddingsContext.reprocess_plate`
- `EmbeddingsContext.reindex_embeddings`
- `EmbeddingsContext.start_classification_training`
- `EmbeddingsContext.transcribe_audio`
- `EmbeddingsContext.generate_description_embedding`
- `EmbeddingsContext.generate_image_embedding`
- `EmbeddingsContext.generate_review_summary`
- `EmbeddingsContext.regenerate_review_description`

### `frigate/embeddings/embeddings.py`

- `get_metadata`: Extract valid event metadata
- `Embeddings.update_stats`
- `Embeddings.get_model_definitions`
- `Embeddings.embed_thumbnail`: Embed thumbnail and optionally insert into DB
- `Embeddings.batch_embed_thumbnail`: Embed thumbnails and optionally insert into DB
- `Embeddings.embed_description`
- `Embeddings.batch_embed_description`
- `Embeddings.reindex`: Rebuild every tracked object embedding from scratch
- `Embeddings._reindex`
- `Embeddings.start_reindex`: Start reindexing in a separate thread if not already running
- `Embeddings._reindex_wrapper`: Wrapper to run reindex and reset running flag when done
- `Embeddings.sync_triggers`
- `Embeddings.write_trigger_thumbnail`: Write the thumbnail to the trigger directory
- `Embeddings.remove_trigger_thumbnail`: Write the thumbnail to the trigger directory
- `Embeddings._calculate_trigger_embedding`: Calculate embedding for a trigger based on its type...

### `frigate/embeddings/maintainer.py`

- `EmbeddingMaintainer._sync_genai_processors`: Create GenAI post processors for cameras that...
- `EmbeddingMaintainer._check_camera_config_updates`: Apply camera config updates and register...
- `EmbeddingMaintainer.run`: Maintain a SQLite-vec database for semantic search
- `EmbeddingMaintainer._check_enrichment_config_updates`: Check for enrichment config updates...
- `EmbeddingMaintainer._remove_custom_classification_processor`: Shut down and drop any running...
- `EmbeddingMaintainer._handle_custom_classification_update`: Handle add/remove of custom...
- `EmbeddingMaintainer._process_requests`: Process embeddings requests
- `EmbeddingMaintainer._process_updates`: Process event updates
- `EmbeddingMaintainer._process_finalized`: Process the end of an event
- `EmbeddingMaintainer._expire_dedicated_lpr`: Remove plates not seen for longer than expiration...
- `EmbeddingMaintainer._process_recordings_updates`: Process recordings updates
- `EmbeddingMaintainer._process_review_updates`: Process review updates
- `EmbeddingMaintainer._publish_runtime_devices`: Push each enrichment's loaded device to the...
- `EmbeddingMaintainer._process_event_metadata`
- `EmbeddingMaintainer._process_frame_updates`: Process event updates
- `EmbeddingMaintainer._process_deferred_results`: Drain results from deferred processors and...
- `EmbeddingMaintainer._embed_thumbnail`: Embed the thumbnail for an event

### `frigate/embeddings/onnx/base_embedding.py`

- `BaseEmbedding._download_model`
- `BaseEmbedding._load_model_and_utils`
- `BaseEmbedding._preprocess_inputs`
- `BaseEmbedding._bgr_to_rgb`
- `BaseEmbedding._process_image`
- `BaseEmbedding._postprocess_outputs`

### `frigate/embeddings/onnx/face_embedding.py`

- `FaceNetEmbedding._load_model_and_utils`
- `FaceNetEmbedding._preprocess_inputs`
- `ArcfaceEmbedding._load_model_and_utils`
- `ArcfaceEmbedding._preprocess_inputs`

### `frigate/embeddings/onnx/jina_v1_embedding.py`

- `JinaV1TextEmbedding._download_model`
- `JinaV1TextEmbedding._load_model_and_utils`
- `JinaV1TextEmbedding._preprocess_inputs`
- `JinaV1ImageEmbedding._load_model_and_utils`
- `JinaV1ImageEmbedding._preprocess_inputs`

### `frigate/embeddings/onnx/jina_v2_embedding.py`

- `JinaV2Embedding._download_model`
- `JinaV2Embedding._load_model_and_utils`
- `JinaV2Embedding._preprocess_image`: Manually preprocess a single image from bytes or...
- `JinaV2Embedding._preprocess_inputs`: Preprocess inputs into a list of real input tensors (no...
- `JinaV2Embedding._postprocess_outputs`: Process ONNX model outputs, truncating each embedding...

### `frigate/embeddings/onnx/lpr_embedding.py`

- `PaddleOCRDetection._load_model_and_utils`
- `PaddleOCRDetection._preprocess_inputs`
- `PaddleOCRClassification._load_model_and_utils`
- `PaddleOCRClassification._preprocess_inputs`
- `PaddleOCRRecognition._load_model_and_utils`
- `PaddleOCRRecognition._preprocess_inputs`
- `LicensePlateDetector._load_model_and_utils`
- `LicensePlateDetector._preprocess_inputs`

### `frigate/embeddings/types.py`

- `fold_runtime_devices`: One device per enrichment from the per model registry

### `frigate/embeddings/util.py`

- `ZScoreNormalization.variance`
- `ZScoreNormalization.stddev`
- `ZScoreNormalization.normalize`
- `ZScoreNormalization._update`
- `ZScoreNormalization.to_dict`
- `ZScoreNormalization.from_dict`

## frigate/events

### `frigate/events/audio.py`

- `get_ffmpeg_command`
- `AudioProcessor.spawn_if_needed`: Start an audio maintainer for the camera once everything it...
- `AudioProcessor.__stop_audio_thread`
- `AudioProcessor.run`
- `AudioEventMaintainer.detect_audio`
- `AudioEventMaintainer.calculate_audio_levels`
- `AudioEventMaintainer.start_or_restart_ffmpeg`
- `AudioEventMaintainer.read_audio`
- `AudioEventMaintainer.stop`: Signal this maintainer to exit its run loop and clean up
- `AudioEventMaintainer.run`
- `AudioTfl.update_labelmap`: Merge configured label overrides into the default audio labelmap
- `AudioTfl._detect_raw`
- `AudioTfl.detect`

### `frigate/events/cleanup.py`

- `EventCleanup.get_removed_camera_labels`: Get a list of distinct labels for removed cameras
- `EventCleanup.get_camera_labels`: Get a list of distinct labels for each camera, updating once...
- `EventCleanup.expire_snapshots`
- `EventCleanup.expire_clips`
- `EventCleanup.run`
- `EventCleanup.refresh_camera_keys`: Track cameras added or removed at runtime
- `EventCleanup.expire_events`: Run one cleanup cycle: expire clips and snapshots, then drop...

### `frigate/events/maintainer.py`

- `should_update_db`: If current_event has updated fields and (clip or snapshot)
- `should_update_state`: If current event should update state, but not necessarily update the db
- `EventProcessor.run`
- `EventProcessor.handle_object_detection`: handle tracked object event updates
- `EventProcessor.handle_external_detection`

## frigate/genai

### `frigate/genai/__init__.py`

- `register_genai_provider`: Register a GenAI provider
- `GenAIClient.ensure_provider`: Ensure a provider is available, retrying initialization if needed
- `GenAIClient.generate_review_description`: Generate a description for the review item activity
- `GenAIClient.generate_review_summary`: Generate a summary of review item descriptions over a...
- `GenAIClient.generate_object_description`: Generate a description for the frame
- `GenAIClient._init_provider`: Initialize the client
- `GenAIClient._send`: Submit a request to the provider
- `GenAIClient.supports_vision`: Whether the model supports vision/image input
- `GenAIClient.supports_toggleable_thinking`: Whether the configured model exposes a per-request...
- `GenAIClient.supports_embeddings`: Whether the configured model can generate embeddings via...
- `GenAIClient.supports_transcription`: Whether the configured model can transcribe audio via...
- `GenAIClient.list_models`: Return the list of model names available from this provider
- `GenAIClient.list_model_capabilities`: Return capability flags for each model the provider serves
- `GenAIClient.get_context_size`: Get the context window size for this provider in tokens
- `GenAIClient.estimate_image_tokens`: Estimate prompt tokens consumed by a single image of the...
- `GenAIClient._count_prompt_tokens`: Prompt tokens the provider reports for a minimal "."...
- `GenAIClient.embed`: Generate embeddings for text and/or images
- `GenAIClient.transcribe`: Transcribe speech audio to text
- `GenAIClient.chat_with_tools`: Send chat messages to LLM with optional tool definitions
- `async GenAIClient.chat_with_tools_stream`: Streaming counterpart to `chat_with_tools`
- `load_providers`

### `frigate/genai/manager.py`

- `GenAIClientManager.update_config`: Store provider configs and build the role→name mapping
- `GenAIClientManager._get_client`: Return the client for *name*, creating it on first access
- `GenAIClientManager.chat_client`: Client configured for the chat role (e.g
- `GenAIClientManager.description_client`: Client configured for the descriptions role (e.g
- `GenAIClientManager.embeddings_client`: Client configured for the embeddings role
- `GenAIClientManager.transcribe_client`: Client configured for the transcribe role
- `GenAIClientManager.role_info`: Return the model selected for each configured role and its...
- `GenAIClientManager.list_models`: Return per-entry model lists and capabilities, keyed by...

### `frigate/genai/plugins/azure-openai.py`

- `AzureOpenAIClient._client_options`: Build the Azure client options from the configured base_url
- `AzureOpenAIClient._init_provider`: Initialize the AzureOpenAI client from the configured base_url
- `AzureOpenAIClient._init_async_provider`: Create an async Azure client for streaming chat
- `AzureOpenAIClient.get_context_size`: Azure does not reliably surface per-model context size;...

### `frigate/genai/plugins/gemini.py`

- `_decode_thought_signature`: Decode a base64-encoded thought_signature carried across...
- `_encode_thought_signature`: Encode bytes thought_signature as base64 so it survives...
- `_decode_data_uri`: Decode a ``data:`` URI into ``(mime_type, bytes)``; None if not a...
- `_tool_names_by_id`: Map each assistant tool call id to its function name
- `_parts_from_content`: Convert OpenAI-style message content (str or multimodal list) to...
- `_stats_from_gemini_usage`: Build a stats dict from a Gemini usage_metadata object
- `GeminiClient._init_provider`: Initialize the client
- `GeminiClient._send`: Submit a request to Gemini
- `GeminiClient.supports_transcription`: Gemini models accept inline audio parts
- `GeminiClient.transcribe`: Transcribe audio by sending it as an inline part alongside a prompt
- `GeminiClient._capabilities_from_models`: Build a per-model capability map from Gemini's...
- `GeminiClient.list_models`: Return available model names from Gemini
- `GeminiClient.list_model_capabilities`: Report per-model capabilities from Gemini's model list
- `GeminiClient.get_context_size`: Get the context window size for Gemini
- `GeminiClient.estimate_image_tokens`: Ask Gemini how many prompt tokens an image of these...
- `GeminiClient._count_tokens`: Return Gemini's prompt-token count for contents, without generating
- `GeminiClient.supports_embeddings`: Whether Gemini reports embedContent support for the...
- `GeminiClient._embedding_model_name`: Model id for embed_content, without a ``models/`` prefix
- `GeminiClient._vector_from_embed`: Read the single embedding vector from an embed_content response
- `GeminiClient._embed_one`: One embed_content call
- `GeminiClient.embed`: Embed each text or image on its own
- `GeminiClient.chat_with_tools`: Send chat messages to Gemini with optional tool definitions
- `async GeminiClient.chat_with_tools_stream`: Stream chat with tools; yields content deltas...

### `frigate/genai/plugins/llama_cpp.py`

- `_stats_from_llama_cpp_chunk`: Build a stats dict from a llama.cpp streaming chunk
- `_parse_launch_arg`: Return the value following `flag` in a positional argv list, or None
- `LlamaCppClient.supports_embeddings`: llama.cpp exposes a /v1/embeddings endpoint for any...
- `LlamaCppClient._auth_headers`: Bearer auth header when an API key is configured, else None
- `LlamaCppClient._get`: GET with the configured auth headers injected
- `LlamaCppClient._post`: POST with the configured auth headers injected
- `LlamaCppClient._server_url`: Return the configured base_url without a trailing slash or /v1
- `LlamaCppClient._fetch_llama_props`: Fetch /props from a llama.cpp server, with llama-swap...
- `LlamaCppClient._init_provider`: Initialize the client and query model metadata from the server
- `LlamaCppClient._get_model_info`: Resolve model metadata from /v1/models with /props fallback
- `LlamaCppClient._send`: Submit a request to llama.cpp server
- `LlamaCppClient.supports_vision`: Whether the loaded model supports vision/image input
- `LlamaCppClient.supports_audio`: Whether the loaded model supports audio input
- `LlamaCppClient.supports_transcription`: Audio-capable models can transcribe through chat...
- `LlamaCppClient.transcribe`: Transcribe audio through the OpenAI-compatible transcriptions route
- `LlamaCppClient._transcribe_via_chat`: Transcribe through /v1/chat/completions, for servers...
- `LlamaCppClient.supports_tools`: Whether the loaded model supports tool/function calling
- `LlamaCppClient.supports_toggleable_thinking`
- `LlamaCppClient._fetch_models_data`: Return the raw /v1/models entries, or an empty list if...
- `LlamaCppClient.list_models`: Return available model IDs from the llama.cpp server
- `LlamaCppClient.list_model_capabilities`: Report input modalities for every model the server...
- `LlamaCppClient.get_context_size`: Get the context window size for llama.cpp
- `LlamaCppClient._count_prompt_tokens`: POST a 1-token chat completion and return reported...
- `LlamaCppClient._build_payload`: Build request payload for chat completions (sync or stream)
- `LlamaCppClient._message_from_choice`: Parse OpenAI-style choice into {content, reasoning,...
- `LlamaCppClient._streamed_tool_calls_to_list`: Convert streamed tool_calls index map to list...
- `LlamaCppClient.embed`: Generate embeddings via llama.cpp /v1/embeddings endpoint
- `LlamaCppClient.chat_with_tools`: Send chat messages to llama.cpp server with optional tool...
- `async LlamaCppClient.chat_with_tools_stream`: Stream chat with tools via OpenAI-compatible...

### `frigate/genai/plugins/ollama.py`

- `_extract_ollama_stats`: Build a stats dict from Ollama's response metadata
- `_flatten_parts`: Collapse ordered text and image parts into Ollama's (content,...
- `_normalize_multimodal_content`: Convert OpenAI-style multimodal content to Ollama's (text,...
- `OllamaClient._model_capabilities`: Capabilities Ollama reports for the configured model, or...
- `OllamaClient.supports_toggleable_thinking`
- `OllamaClient.supports_embeddings`: Whether Ollama reports the configured model as an...
- `OllamaClient._auth_headers`
- `OllamaClient._init_provider`: Initialize the client
- `OllamaClient._clean_schema_for_ollama`: Strip Pydantic metadata from a JSON schema for Ollama...
- `OllamaClient._send`: Submit a request to Ollama through the chat API, the same path the...
- `OllamaClient.list_models`: Return available model names from the Ollama server
- `OllamaClient.get_context_size`: Get the context window size for Ollama
- `OllamaClient._count_prompt_tokens`: Send a 1-token chat request and return Ollama's...
- `OllamaClient.embed`: Generate embeddings via Ollama's /api/embed endpoint
- `OllamaClient._build_request_params`: Build request_messages and params for chat (sync or stream)
- `OllamaClient._message_from_response`: Parse Ollama chat response into {content, tool_calls,...
- `OllamaClient.chat_with_tools`
- `async OllamaClient.chat_with_tools_stream`: Stream chat with tools; yields content deltas...

### `frigate/genai/plugins/openai.py`

- `_stats_from_openai_usage`: Build a stats dict from an OpenAI-compatible usage object
- `_context_size_from_model`: Read the context window from an OpenAI-compatible /models entry
- `OpenAIClient._client_options`: Build the constructor options shared by the sync and async clients
- `OpenAIClient._init_provider`: Initialize the client
- `OpenAIClient._init_async_provider`: Create an async client for streaming chat
- `OpenAIClient._send`: Submit a request to OpenAI
- `OpenAIClient.supports_transcription`: OpenAI exposes /v1/audio/transcriptions for its speech...
- `OpenAIClient.transcribe`: Transcribe audio via the OpenAI audio transcriptions endpoint
- `OpenAIClient.list_models`: Return available model IDs from the OpenAI-compatible API
- `OpenAIClient.get_context_size`: Get the context window size for OpenAI
- `OpenAIClient.chat_with_tools`: Send chat messages to OpenAI with optional tool definitions
- `async OpenAIClient.chat_with_tools_stream`: Stream chat with tools; yields content deltas...

### `frigate/genai/prompts.py`

- `get_review_field_guidelines`: Return per-field response guidance with the style preset applied
- `build_review_description_prompt`: Build the prompt for review activity description generation
- `build_review_description_response_format`: Build the structured-output JSON schema for review...
- `build_review_summary_prompt`: Build the prompt for a multi-event review summary
- `build_object_description_prompt`: Build the prompt for a per-object description
- `get_attribute_classifications`: Return enabled custom classification models of `attribute` type
- `get_tool_definitions`: Get OpenAI-compatible tool definitions for Frigate
- `get_write_tool_names`: Names of the tools whose `access` is "write" (they change state)
- `strip_tool_access`: Drop the Frigate-only `access` field before handing tools to a provider
- `build_chat_system_prompt`: Build the system prompt for the chat completion endpoint

### `frigate/genai/utils.py`

- `to_jpeg`: Convert image bytes to JPEG
- `synthetic_jpeg`: A flat gray JPEG of the given dimensions, for measuring image token cost
- `interleave_images`: The prompt, then each image preceded by its caption when one is given
- `parse_tool_calls_from_message`: Parse tool_calls from an OpenAI-style message dict
- `build_assistant_message_for_conversation`: Build the assistant message dict in OpenAI format...

## frigate/jobs

### `frigate/jobs/debug_replay.py`

- `_set_active_runner`
- `get_active_runner`
- `DebugReplayJob.to_dict`: Whitelisted payload for the job_state WS topic
- `DebugReplaySource.source_camera`: Camera name the replay is derived from
- `DebugReplaySource.start_ts`: Unix timestamp marking the start of the replay range
- `DebugReplaySource.end_ts`: Unix timestamp marking the end of the replay range
- `DebugReplaySource.validate`: Raise ValueError if the source has no usable content
- `DebugReplaySource.ffmpeg_input_args`: Return ffmpeg input args (including -i)
- `DebugReplaySource.cleanup`: Remove any temp files the source created in working_dir
- `RecordingDebugReplaySource.source_camera`
- `RecordingDebugReplaySource.start_ts`
- `RecordingDebugReplaySource.end_ts`
- `RecordingDebugReplaySource.validate`
- `RecordingDebugReplaySource.ffmpeg_input_args`
- `ExportDebugReplaySource.source_camera`
- `ExportDebugReplaySource.start_ts`
- `ExportDebugReplaySource.end_ts`
- `ExportDebugReplaySource.validate`
- `ExportDebugReplaySource.ffmpeg_input_args`
- `DebugReplayJobRunner.cancel`: Request cancellation
- `DebugReplayJobRunner.is_cancelled`
- `DebugReplayJobRunner._record_proc`
- `DebugReplayJobRunner._broadcast`
- `DebugReplayJobRunner.run`
- `DebugReplayJobRunner._finalize_cancelled`
- `_remove_silent`
- `start_debug_replay_job`: Validate, create job, start runner
- `cancel_debug_replay_job`: Signal the active runner to cancel
- `wait_for_runner`: Join the active runner

### `frigate/jobs/export.py`

- `ExportJob.to_dict`: Convert to dictionary for API responses
- `ExportQueueWorker.run`
- `JobStatePublisher.publish`
- `ExportJobManager._broadcast_all_jobs`: Publish aggregate export job state via the job_state...
- `ExportJobManager._make_progress_callback`: Build a callback the exporter can invoke during...
- `ExportJobManager._schedule_job_cleanup`: Drop a completed job from ``self.jobs`` after a...
- `ExportJobManager.ensure_started`: Ensure worker threads are started exactly once
- `ExportJobManager._restart_dead_workers_locked`
- `ExportJobManager.enqueue`: Queue a job for background execution
- `ExportJobManager.get_job`: Get a job by ID
- `ExportJobManager.list_active_jobs`: List queued and running jobs
- `ExportJobManager.cancel_queued_jobs_for_case`: Cancel queued export jobs assigned to a...
- `ExportJobManager.available_slots`: Approximate number of additional jobs that could be queued...
- `ExportJobManager.run_job`: Execute a queued export job
- `_get_max_concurrent`
- `reap_stale_exports`: Sweep Export rows stuck with in_progress=True from previous sessions
- `get_export_job_manager`: Get or create the singleton export job manager
- `start_export_job`: Queue an export job and return its ID
- `get_export_job`: Get a queued or completed export job by ID
- `list_active_export_jobs`: List queued and running export jobs
- `cancel_queued_export_jobs_for_case`: Cancel queued export jobs that still point at a deleted case
- `available_export_queue_slots`: Approximate number of additional export jobs that could be...

### `frigate/jobs/job.py`

- `Job.to_dict`: Convert to dictionary for WebSocket transmission

### `frigate/jobs/manager.py`

- `_get_lock`: Get or create a lock for the specified job type
- `set_current_job`: Set the current job for a given job type
- `clear_current_job`: Clear the current job for a given job type, optionally checking the ID
- `get_current_job`: Get the current running/queued job for a given job type, if any
- `get_job_by_id`: Get job by ID
- `job_is_running`: Check if a job of the given type is currently running or queued

### `frigate/jobs/media_sync.py`

- `MediaSyncRunner.run`: Execute the media sync job and broadcast status updates
- `MediaSyncRunner._broadcast_status`: Broadcast job status update via IPC to all WebSocket...
- `start_media_sync_job`: Start a new media sync job if none is currently running
- `get_current_media_sync_job`: Get the current running/queued media sync job, if any
- `get_media_sync_job_by_id`: Get media sync job by ID

### `frigate/jobs/motion_search.py`

- `MotionSearchMetrics.to_dict`: Convert to dictionary
- `MotionSearchResult.to_dict`: Convert to dictionary
- `MotionSearchJob.to_dict`: Convert to dictionary for WebSocket transmission
- `create_polygon_mask`: Create a binary mask from normalized polygon coordinates
- `compute_roi_crop_and_scale`: Compute the ROI crop box and never-upscale scaled dimensions
- `build_scaled_roi_mask`: Rasterize the polygon mask at the scaled ROI size
- `detect_motion_scaled`: Detect motion across pre-cropped, pre-scaled gray frames
- `compute_roi_bbox_normalized`: Compute the bounding box of the ROI in normalized coordinates (0-1)
- `heatmap_overlaps_roi`: Check if a sparse motion heatmap has any overlap with the ROI...
- `segment_passes_activity_gate`: Check if a segment passes the activity gate
- `segment_passes_heatmap_gate`: Check if a segment passes the heatmap overlap gate
- `resolve_internal_port`: Return the unauthenticated internal nginx port for VOD requests
- `build_vod_url`: Build the internal VOD HLS URL for a camera time range
- `MotionSearchRunner.run`: Execute the motion search job
- `MotionSearchRunner._broadcast_status`: Broadcast job status update via IPC to WebSocket...
- `MotionSearchRunner._should_stop`: Check if processing should stop due to cancellation or...
- `MotionSearchRunner._execute_search`: Main search execution logic
- `MotionSearchRunner._emit_progress`: Throttled intra-run progress broadcast (scanning cursor)
- `MotionSearchRunner._detect_with_progress`: Run detection while firing throttled progress as...
- `MotionSearchRunner._decode_vod`
- `MotionSearchRunner._process_run`: Decode one run's VOD stream and detect motion
- `MotionSearchRunner._process_run_cadence`: Fixed-cadence fallback: fps-filtered VOD decode,...
- `MotionSearchRunner._merge_run`: Fold one run's output into the running results; stream + dedup
- `MotionSearchRunner._search_runs`: Decode runs (parallel pool when enabled), merge in order,...
- `MotionSearchRunner._deduplicate_results`: Deduplicate results that are too close together
- `_evict_finished_jobs`: Drop jobs that finished more than FINISHED_JOB_TTL ago
- `_is_active`: True while the job's thread may still be running and holding a slot
- `stop_all_motion_search_jobs`: Cancel all running motion search jobs for clean shutdown
- `start_motion_search_job`: Start a new motion search job
- `get_motion_search_job`: Get a motion search job by ID
- `cancel_motion_search_job`: Cancel a motion search job

### `frigate/jobs/motion_search_batch.py`

- `coalesce_runs`: Group gate-passing segments into time-contiguous runs
- `build_segment_time_map`: Build a (stream_offset, abs_start, duration) row per segment in a run
- `stream_time_to_absolute`: Map a VOD stream time to an absolute timestamp via the run's table

### `frigate/jobs/motion_search_decode.py`

- `_hwaccel_output_format`: Return the ``-hwaccel_output_format`` value in ffmpeg args, or None
- `resolve_motion_decode_args`: Resolve the ffmpeg hwaccel decode args for a camera's recordings
- `_read_exact`: Read exactly ``size`` bytes from a pipe, or None at clean EOF
- `keyframe_sampling_eligible`: True if keyframes are dense and regular enough for keyframe-only...
- `build_vod_decode_command`: Build the ffmpeg argv to decode a VOD HLS URL
- `_run_vod_decode`: Run one VOD decode, yielding raw frames; retry in software if empty
- `iter_vod_frames`: Decode a VOD HLS URL and yield raw frames in order
- `probe_vod_keyframe_pts`: Return keyframe presentation timestamps (VOD stream time) in order
- `probe_video_dimensions`: Return (width, height, fps) for a recording's video stream, or None

### `frigate/jobs/vlm_watch.py`

- `VLMWatchJob.to_dict`
- `VLMWatchRunner.run`
- `VLMWatchRunner._run_iteration`: Run one VLM analysis iteration
- `VLMWatchRunner._wait_for_trigger`: Wait up to max_wait seconds, returning early if a relevant...
- `VLMWatchRunner._detection_matches_filters`: Return True if any tracked object passes the...
- `VLMWatchRunner._build_system_prompt`
- `VLMWatchRunner._send_notification`: Publish a camera_monitoring event so downstream handlers...
- `VLMWatchRunner._broadcast_status`
- `start_vlm_watch_job`: Start a new VLM watch job
- `stop_vlm_watch_job`: Cancel the current VLM watch job
- `get_vlm_watch_job`: Return the current (or most recent) VLM watch job

## frigate/motion

### `frigate/motion/__init__.py`

- `MotionDetector.detect`: Detect motion and return motion boxes
- `MotionDetector.is_calibrating`: Return if motion is recalibrating
- `MotionDetector.update_mask`: Update the motion mask after a config change
- `MotionDetector.stop`: Stop any ongoing work and processes

### `frigate/motion/frigate_motion.py`

- `FrigateMotionDetector.is_calibrating`
- `FrigateMotionDetector.detect`

### `frigate/motion/improved_motion.py`

- `ImprovedMotionDetector.is_calibrating`
- `ImprovedMotionDetector.detect`
- `ImprovedMotionDetector.update_mask`
- `ImprovedMotionDetector.stop`: stop the motion detector

## frigate/notices

### `frigate/notices/__init__.py`

- `install_registry`: Send this process's notices straight to the registry
- `raise_notice`: Record a notice, or count another occurrence of it
- `resolve_notice`: Delete a notice once its problem is fixed
- `resolve_kind`: Delete every notice of a kind
- `flush_notices`: Write repeats the registry held back
- `_send`

### `frigate/notices/registry.py`

- `NoticeRegistry.subscribe`: Call listener after every change to the notices
- `NoticeRegistry._notify`
- `NoticeRegistry.apply`: Apply one update message built by frigate.notices
- `NoticeRegistry.raise_notice`: Insert a notice or count another occurrence of it
- `NoticeRegistry.flush`: Write the repeats that batch_repeats kinds held back
- `NoticeRegistry.resolve`: Delete a notice if present
- `NoticeRegistry.resolve_kind`: Delete every notice of a kind
- `NoticeRegistry.resolve_camera`: Drop the notices and check mutes of a camera being deleted
- `NoticeRegistry.acknowledge`: Hide a notice until it happens again
- `NoticeRegistry.mute`: Hide a notice or check row for good
- `NoticeRegistry.unhide`: Show an acknowledged or muted row again
- `NoticeRegistry.unhide_all`: Show every acknowledged and muted row again
- `NoticeRegistry.muted_checks`: Muted config and stream check rows, newest first
- `NoticeRegistry.active`: Notices most severe first, then most recent first
- `NoticeRegistry.stats`: Lifetime counts per kind, for later analytics
- `NoticeRegistry.reset_analytics_baseline`: Count analytics notices from now on, for a new...
- `NoticeRegistry._write_held`
- `NoticeRegistry._write_repeats`
- `NoticeRegistry._prune`
- `NoticeRegistry._bump_occurrences`

### `frigate/notices/types.py`

- `NoticeKind.link_for`: The link with params filled in, or None if a param is missing
- `notice_id`: The row id for a kind and optional scope

## frigate/object_detection

### `frigate/object_detection/base.py`

- `ObjectDetector.detect`
- `BaseLocalDetector._transform_input`
- `BaseLocalDetector.detect`
- `LocalObjectDetector.detect_raw`
- `AsyncLocalObjectDetector.async_send_input`
- `AsyncLocalObjectDetector.async_receive_output`
- `map_input_frame`: Map a camera's detection input segment as this model's input tensor
- `DetectorRunner.create_output_shm`
- `DetectorRunner.run`
- `AsyncDetectorRunner.create_output_shm`
- `AsyncDetectorRunner._detect_worker`
- `AsyncDetectorRunner._result_worker`
- `AsyncDetectorRunner.run`
- `ObjectDetectProcess.stop`
- `ObjectDetectProcess.start_or_restart`
- `RemoteObjectDetector.detect`
- `RemoteObjectDetector.cleanup`

### `frigate/object_detection/util.py`

- `create_detection_input_shm`: Create the shared memory a camera hands detection frames through
- `RequestStore.__get_request_id`
- `RequestStore.put`
- `RequestStore.get`
- `ResponseStore.put`
- `ResponseStore.get`
- `tensor_transform`

## frigate/output

### `frigate/output/birdseye.py`

- `get_standard_aspect_ratio`: Ensure that only standard aspect ratios are used
- `get_canvas_shape`: Get birdseye canvas shape
- `Canvas.get_aspect`
- `Canvas.get_coefficient`
- `Canvas.set_coefficient`
- `Canvas.get_camera_aspect`
- `FFMpegConverter.recreate_birdseye_pipe`
- `FFMpegConverter.__write`
- `FFMpegConverter.read`
- `FFMpegConverter.exit`
- `FFMpegConverter.run`
- `BroadcastThread.run`
- `BirdsEyeFrameManager.add_camera`: Add a camera to self.cameras with the correct structure
- `BirdsEyeFrameManager.remove_camera`: Remove a camera from self.cameras
- `BirdsEyeFrameManager.sort_cameras`: Sort cameras by birdseye order, falling back to name when...
- `BirdsEyeFrameManager.clear_frame`
- `BirdsEyeFrameManager.copy_to_position`
- `BirdsEyeFrameManager.camera_threshold_active`: Return whether activity subject to...
- `BirdsEyeFrameManager.camera_live_active`: Return whether activity that ends the moment it...
- `BirdsEyeFrameManager.get_camera_coordinates`: Return the coordinates of each camera in the...
- `BirdsEyeFrameManager.update_frame`: Update birdseye, optionally with a new frame
- `BirdsEyeFrameManager.calculate_layout`: Calculate the optimal layout for 2+ cameras
- `BirdsEyeFrameManager.update`: Update birdseye for a specific camera with new frame data
- `Birdseye.__send_new_frame`
- `Birdseye.all_cameras_disabled`
- `Birdseye.check_review_updates`: Drain review updates so each camera's active severity stays...
- `Birdseye.add_camera`: Add a camera to the birdseye manager
- `Birdseye.remove_camera`: Remove a camera from the birdseye manager
- `Birdseye.write_data`
- `Birdseye.stop`

### `frigate/output/camera.py`

- `FFMpegConverter.__write`
- `FFMpegConverter.read`
- `FFMpegConverter.exit`
- `FFMpegConverter.run`
- `BroadcastThread.run`
- `JsmpegCamera.write_frame`
- `JsmpegCamera.stop`

### `frigate/output/output.py`

- `check_disabled_camera_update`: Check if camera is disabled / offline and needs an update
- `OutputProcess.is_debug_replay_camera`
- `OutputProcess.add_camera`
- `OutputProcess.run`
- `move_preview_frames`

### `frigate/output/preview.py`

- `get_cache_image_name`: Get the image name in cache
- `is_camera_preview_frame`: Check whether a cached preview frame file belongs to the camera
- `get_most_recent_preview_frame`: Get the most recent preview frame for a camera
- `FFMpegConverter.run`
- `PreviewRecorder.reset_frame_cache`
- `PreviewRecorder.should_write_frame`: Decide if this frame should be added to PREVIEW
- `PreviewRecorder.write_frame_to_cache`
- `PreviewRecorder.write_data`
- `PreviewRecorder.flag_offline`
- `PreviewRecorder.stop`
- `get_active_objects`: get active objects for detection

### `frigate/output/ws_auth.py`

- `_get_valid_ws_roles`
- `ws_has_camera_access`: Return True when a websocket client is authorized for the camera path

## frigate/ptz

### `frigate/ptz/autotrack.py`

- `calculate_max_target_box`: Return the largest target box ratio allowed for a zoom factor
- `ptz_moving_at_frame_time`
- `transform_is_finite`: Return True if a norfair coordinate transform contains only finite...
- `PtzMotionEstimator.motion_estimator`
- `PtzAutoTracker.run`
- `async PtzAutoTracker._autotracker_setup`
- `PtzAutoTracker._disable`
- `PtzAutoTracker._reset_tracked_object_metrics`
- `async PtzAutoTracker._wait_until_stopped`
- `async PtzAutoTracker._calibrate_camera`
- `PtzAutoTracker._calculate_move_coefficients`
- `PtzAutoTracker._predict_movement_time`
- `PtzAutoTracker._predict_target_box`
- `PtzAutoTracker._calculate_tracked_object_metrics`
- `async PtzAutoTracker._process_move_queue`
- `PtzAutoTracker._enqueue_move`
- `PtzAutoTracker._touching_frame_edges`
- `PtzAutoTracker._get_valid_velocity`
- `PtzAutoTracker._get_distance_threshold`
- `PtzAutoTracker._should_zoom_in`
- `PtzAutoTracker._autotrack_move_ptz`
- `PtzAutoTracker._autotrack_move_zoom_only`
- `PtzAutoTracker._get_zoom_amount`
- `PtzAutoTracker.autotrack_object`
- `PtzAutoTracker.end_object`
- `async PtzAutoTracker.camera_maintenance`

### `frigate/ptz/onvif.py`

- `OnvifController._run_event_loop`: Run the event loop in a separate thread
- `async OnvifController._init_cameras`: Initialize all configured cameras
- `async OnvifController._poll_config_updates`: Poll for ONVIF config updates and re-initialize...
- `async OnvifController._close_camera`: Close the ONVIF client session for a camera
- `async OnvifController._remove_camera`: Tear down the ONVIF session for a camera removed at...
- `async OnvifController._reinit_camera`: Re-initialize a camera after config change
- `async OnvifController._init_single_camera`: Initialize a single camera by name
- `async OnvifController._init_onvif`
- `async OnvifController._stop`
- `async OnvifController._move`
- `async OnvifController._move_relative`
- `async OnvifController._move_to_preset`
- `async OnvifController._zoom`
- `async OnvifController._zoom_absolute`
- `async OnvifController._focus`
- `async OnvifController.handle_command_async`: Handle ONVIF commands asynchronously
- `OnvifController.handle_command`: Handle ONVIF commands by scheduling them in the event loop
- `OnvifController._camera_info`
- `async OnvifController.get_camera_info`: Get ptz capabilities and presets, attempting to...
- `async OnvifController.get_service_capabilities`
- `async OnvifController.get_camera_status`
- `async OnvifController._shutdown`: Close the camera sessions and cancel the tasks running on...
- `OnvifController.close`: Gracefully shut down the ONVIF controller

## frigate/record

### `frigate/record/cleanup.py`

- `_filter_reviews_for_pass`: Limit reviews to those still within this pass's per-severity...
- `RecordingCleanup.clean_tmp_previews`: delete any previews in the cache that are more than 1...
- `RecordingCleanup.clean_tmp_clips`: delete any clips in the cache that are more than 1 hour old
- `RecordingCleanup.truncate_wal`: check if the WAL needs to be manually truncated
- `RecordingCleanup.expire_review_segments`: Delete review segments that are expired
- `RecordingCleanup.expire_existing_camera_recordings`: Delete recordings for one stream of an...
- `RecordingCleanup.expire_camera_previews`: Delete previews that no longer have recordings on...
- `RecordingCleanup.expire_recordings`: Delete recordings based on retention config
- `RecordingCleanup.run`

### `frigate/record/export.py`

- `StreamRun.duration`
- `_lead_in`: Output seconds a chapter source plays before its first wall second
- `_base_flag`: Return a flag's base name, lowercased and without its stream specifier
- `_validate_filtergraph`: Validate a filtergraph value, allowing only filters in _SAFE_FILTERS
- `validate_ffmpeg_args`: Validate user-provided custom export ffmpeg args with an allowlist
- `normalize_ffmpeg_args`: Rejoin args with single spaces
- `export_video_path`: Path an export's video is stored at once the user has named it
- `RecordingExporter._emit_progress`: Invoke the progress callback if one was supplied
- `RecordingExporter._expected_output_duration_seconds`: Compute the expected duration of the...
- `RecordingExporter.pinned_stream`: The stream type this export is pinned to, or None for auto
- `RecordingExporter._resolve_coverage`: Resolve the export range into the spans the VOD...
- `RecordingExporter._audio_is_uniform`: Whether every stream in range carries audio with the...
- `RecordingExporter._merged_spans`
- `RecordingExporter._prepare_stream_runs`: Stage each stream run to a temp file when the range...
- `RecordingExporter._planned_stream_runs`: The runs a mixed range is staged as, one pinned vod...
- `RecordingExporter._staged_chapter_windows`: Chapter windows for the staged files as they were...
- `RecordingExporter._stream_runs`: Collapse the merged spans into contiguous runs of one stream...
- `RecordingExporter._split_long_run`: Break a run into playlist-sized pieces
- `RecordingExporter._internal_port`: The API port to fetch VOD playlists from
- `RecordingExporter._vod_url`: A VOD playlist URL, pinned to one stream type when given
- `RecordingExporter._staged_run_path`
- `RecordingExporter._probe_stream_resolution`: Probe one recording from a run for its resolution
- `RecordingExporter._staged_progress`: Map one run's 0-100 progress onto its slice of the whole...
- `RecordingExporter._stage_run_command`: Build the ffmpeg command that renders one run to a...
- `RecordingExporter._stage_stream_runs`: Render each run to its own temp file, one stream type...
- `RecordingExporter._cleanup_staged_runs`: Remove any temp files left behind by staging
- `RecordingExporter._get_recordings_for_range`: Fetch one stream type's recording rows...
- `RecordingExporter._sum_source_duration_seconds`: Sum saved-video seconds inside [start_time,...
- `RecordingExporter._run_ffmpeg_with_progress`: Delegate to the shared helper, mapping percent...
- `RecordingExporter.get_datetime_from_timestamp`
- `RecordingExporter._chapter_metadata_path`
- `RecordingExporter._build_chapter_metadata_file`: Write an FFmpeg metadata file with chapters...
- `RecordingExporter._build_recording_segment_chapter_metadata_file`: Write an FFmpeg metadata...
- `RecordingExporter.save_thumbnail`
- `RecordingExporter.get_record_export_command`
- `RecordingExporter._finish_record_export_command`: Apply encoding, chapters, and metadata to a...
- `RecordingExporter.get_preview_export_command`
- `RecordingExporter.run`
- `RecordingExporter._discard_failed_export`: Drop the partial output and the row that promised it
- `RecordingExporter._run_export`
- `migrate_exports`

### `frigate/record/maintainer.py`

- `parse_cache_segment_name`: Parse a cache segment basename into (camera, stream_type, date)
- `format_segment_details`: Comma separated facts about a segment, for discard warnings
- `segment_path_time`: Timestamp a segment's recording path is built from, or None if...
- `SegmentInfo.should_discard_segment`
- `RecordingMaintainer._get_last_segment_end`: Return the last known capture end time for a...
- `RecordingMaintainer._resolve_segment_start`: Resolve a segment's true start time from its...
- `async RecordingMaintainer.move_files`
- `RecordingMaintainer._expire_stale_recordings_info`
- `async RecordingMaintainer._validate_in_order`: Validate a segment, always releasing the next...
- `RecordingMaintainer.drop_segment`
- `async RecordingMaintainer.validate_and_move_segment`
- `RecordingMaintainer._compute_motion_heatmap`: Compute a 16x16 motion intensity heatmap from...
- `RecordingMaintainer.segment_stats`
- `async RecordingMaintainer.move_segment`
- `RecordingMaintainer.run`

### `frigate/record/record.py`

- `RecordProcess.run`

## frigate/review

### `frigate/review/maintainer.py`

- `PendingReviewSegment.add_object`: Add a tracked object's label, sub label, and zones to the...
- `PendingReviewSegment.add_manual_detection`: Add a manual event's label and sub label to the...
- `PendingReviewSegment.update_frame`
- `PendingReviewSegment.save_full_frame`
- `PendingReviewSegment.get_data`
- `ActiveObjects.has_active_objects`
- `ActiveObjects.has_activity_category`
- `ActiveObjects.get_all_objects`
- `ReviewSegmentMaintainer._publish_segment_start`: New segment
- `ReviewSegmentMaintainer._publish_segment_update`: Update segment
- `ReviewSegmentMaintainer._publish_segment_end`: End segment
- `ReviewSegmentMaintainer._activate_segment`: Make a segment the camera's active one, attaching...
- `ReviewSegmentMaintainer.handle_classification_state_change`: Attach a verified state...
- `ReviewSegmentMaintainer.forcibly_end_segment`: Forcibly end the pending segment for a camera
- `ReviewSegmentMaintainer._publish_pending_detections`: Publish the detections held while an...
- `ReviewSegmentMaintainer.get_manual_event_severity`: Determine the review severity for a...
- `ReviewSegmentMaintainer._handle_camera_removed`: Close out a deleted camera's segment so a...
- `ReviewSegmentMaintainer._track_pending_detection`: Hold detection-level activity seen after...
- `ReviewSegmentMaintainer.update_existing_segment`: Validate if existing review segment should...
- `ReviewSegmentMaintainer.check_if_new_segment`: Check if a new review segment should be created
- `ReviewSegmentMaintainer.run`

### `frigate/review/review.py`

- `ReviewProcess.run`

### `frigate/review/severity.py`

- `get_review_severity`: Get the review severity a tracked object qualifies for on the...

## frigate/service_manager

### `frigate/service_manager/multiprocessing.py`

- `async BaseServiceProcess.on_start`
- `async BaseServiceProcess.on_stop`
- `BaseServiceProcess.pid`
- `BaseServiceProcess._run`
- `BaseServiceProcess.before_start`
- `BaseServiceProcess.after_start`
- `BaseServiceProcess.before_run`
- `BaseServiceProcess.after_run`
- `BaseServiceProcess.run`
- `ServiceProcess.stop_event`
- `ServiceProcess.before_start`
- `ServiceProcess.before_run`

### `frigate/service_manager/multiprocessing_waiter.py`

- `MultiprocessingWaiter.wait_for_sentinel`: Create an asyncio.Future tracking a sentinel for...
- `MultiprocessingWaiter.run`
- `async wait`: Wait for the supplied object to be ready

### `frigate/service_manager/service.py`

- `Service.name`
- `Service.manager`: The service manager this service is registered with
- `Service.start`: Start this service
- `Service.stop`: Stop this service
- `Service.restart`: Restart this service
- `async Service.on_start`
- `async Service.on_stop`
- `async Service.on_restart`
- `ServiceManager.name`: The name of this service manager
- `ServiceManager.logger`: The logger used by this service manager
- `ServiceManager.current`: The service manager set in the current context (async task or thread)
- `ServiceManager.make_current`: Make this the current service manager
- `ServiceManager.run_task`: Run an async task in the service manager thread
- `ServiceManager.shutdown`: Shutdown the service manager thread
- `ServiceManager._ensure_running`
- `ServiceManager._send_command`
- `ServiceManager._register`: Register a service with the service manager
- `ServiceManager._run_command`: Execute a command and add it to the tasks set
- `async ServiceManager._monitor_command_queue`: The main function of the background thread
- `async ServiceManager._shutdown`: Ensure all commands have been queued & executed
- `AtomicCounter.add`
- `AtomicCounter.sub`
- `AtomicCounter.value`

## frigate/stats

### `frigate/stats/emitter.py`

- `cpu_average`: A process's CPU use averaged over its lifetime, or None if unknown
- `EpisodeTracker.update`: Return the cameras whose episode qualified on this sample
- `StatsEmitter.get_latest_stats`: Get latest stats
- `StatsEmitter.get_stats_history`: Get stats history
- `StatsEmitter.stats_init`
- `StatsEmitter._check_update_notice`: Raise or resolve the update notice from the tracked...
- `StatsEmitter._refresh_latest_version`: Refresh the latest release on a daemon thread so the...
- `StatsEmitter._update_shm_notice`: Raise the shm notice while /dev/shm is smaller than the...
- `StatsEmitter._update_notices`: Update notices based on current stats or time
- `StatsEmitter.run`

### `frigate/stats/hardware.py`

- `_is_amd_vaapi`: Cached vaapi driver check, the driver cannot change at runtime
- `_present_hardware`
- `_gpu_device_nodes_exist`: Whether the GPU's device nodes are visible to this container
- `_present_gpu`: The hardware name of the first usable GPU found on this system, if any
- `_poll_nvidia`
- `_poll_jetson`
- `_poll_intel_gpu`
- `_poll_amd_gpu`
- `_poll_rockchip`
- `_poll_rpi`
- `_poll_intel_npu`
- `_poll_axengine`
- `_hwaccel_hardware`: Map an ffmpeg hwaccel arg string (preset or raw args) to a hardware name
- `HardwareStats.set_config`: Follow a runtime config swap and recalculate the monitored hardware
- `HardwareStats.update_config`: Recalculate all hardware that needs to be monitored from the config
- `HardwareStats.update_stats`: Poll the monitored hardware concurrently and fill usage stats
- `HardwareStats.stop`
- `HardwareStats._scan_ffmpeg`: Hardware used by camera hwaccel args (presets or raw ffmpeg args)
- `HardwareStats._scan_detectors`: Hardware used by the configured detection models
- `HardwareStats._scan_enrichments`: Hardware used by enabled enrichments, resolved to the...
- `read_temperature`: Read a sysfs temperature file, converting millidegrees to degrees
- `get_hardware_temperatures`: Per unit temperatures for a detector type, in stable device order

### `frigate/stats/intel_gpu_info.py`

- `IntelGpuNameResolver.get_names`
- `IntelGpuNameResolver._format_pdev`
- `IntelGpuNameResolver._resolve_name`: Build a display name for a GPU
- `IntelGpuNameResolver._normalize_name`
- `IntelGpuNameResolver._strip_trademarks`

### `frigate/stats/prometheus.py`

- `CustomCollector.add_metric`
- `CustomCollector.add_metric_process`
- `CustomCollector.collect`
- `update_metrics`: Updates the Prometheus metrics with the given stats data
- `get_metrics`: Returns the Prometheus metrics in text format

### `frigate/stats/util.py`

- `get_latest_version`
- `_version_tuple`
- `_is_prerelease`
- `is_newer_version`: Whether latest is a release newer than the running version
- `stats_init`
- `_monotonic_to_wall`: Convert a monotonic timestamp to wall clock time, keeping 0 as unset
- `get_detector_stats`: Get stats for all detectors, including temperatures based on...
- `embeddings_stats`: Enrichment speed metrics plus the device each enrichment loaded on
- `frame_percent`: Share of a camera's frames, in percent, that a rate such as...
- `get_go2rtc_pid`: Find the pid of the running go2rtc process in the cpu usages
- `stats_snapshot`: Get a snapshot of the current stats that are being tracked

## frigate/track

### `frigate/track/__init__.py`

- `ObjectTracker.match_and_update`

### `frigate/track/centroid_tracker.py`

- `CentroidTracker.register`
- `CentroidTracker.deregister`
- `CentroidTracker.update_position`
- `CentroidTracker.is_expired`
- `CentroidTracker.update`
- `CentroidTracker.update_frame_times`
- `CentroidTracker.match_and_update`

### `frigate/track/norfair_tracker.py`

- `distance`
- `frigate_distance`
- `histogram_distance`
- `NorfairTracker._create_tracker`: Helper function to create a tracker with given configuration
- `NorfairTracker._tracker_selection`
- `NorfairTracker.sync_trackers`: Rebuild the trackers when the config that selects them has changed
- `NorfairTracker._default_mode`: Pick the default tracker from saved config, not the runtime toggle
- `NorfairTracker.get_tracker`: Get the tracker that match_and_update feeds this label's...
- `NorfairTracker.register`
- `NorfairTracker.deregister`
- `NorfairTracker.update_position`
- `NorfairTracker.is_expired`
- `NorfairTracker.update`
- `NorfairTracker.update_frame_times`
- `NorfairTracker.match_and_update`
- `NorfairTracker.print_objects_as_table`: Used for helping in debugging
- `NorfairTracker.debug_draw`

### `frigate/track/object_processing.py`

- `TrackedObjectProcessor.create_camera_state`: Creates a new camera state
- `TrackedObjectProcessor.should_save_snapshot`
- `TrackedObjectProcessor.should_retain_recording`
- `TrackedObjectProcessor.should_mqtt_snapshot`
- `TrackedObjectProcessor.update_mqtt_motion`
- `TrackedObjectProcessor.get_camera_state`: Returns the state for a camera, or None if it does...
- `TrackedObjectProcessor.get_camera_states`: Returns a snapshot of camera states that is safe...
- `TrackedObjectProcessor.get_best`
- `TrackedObjectProcessor.get_current_frame`
- `TrackedObjectProcessor.get_current_frame_time`: Returns the latest frame time for a given camera
- `TrackedObjectProcessor.set_sub_label`: Update sub label for given event id
- `TrackedObjectProcessor.set_object_attribute`: Update attribute for given event id
- `TrackedObjectProcessor.save_lpr_snapshot`
- `TrackedObjectProcessor.create_manual_event`
- `TrackedObjectProcessor.create_lpr_event`
- `TrackedObjectProcessor.end_manual_event`
- `TrackedObjectProcessor.force_end_all_events`: Ends all active events on camera when disabling
- `TrackedObjectProcessor.run`

### `frigate/track/stationary_classifier.py`

- `get_stationary_threshold`: Get the stationary thresholds for a given object label
- `StationaryMotionClassifier.reset`
- `StationaryMotionClassifier._extract_y_crop`: Extract and normalize Y-plane crop from bounding box
- `StationaryMotionClassifier.ensure_anchor`: Initialize anchor crop from stable median box when...
- `StationaryMotionClassifier.on_active`: Reset state when object becomes active to allow...
- `StationaryMotionClassifier.evaluate`: Return True to keep stationary, False to flip to active

### `frigate/track/tracked_object.py`

- `TrackedObject._is_false_positive`
- `TrackedObject.compute_score`: get median of scores for object
- `TrackedObject.update`
- `TrackedObject.to_dict`
- `TrackedObject.is_active`
- `TrackedObject.is_stationary`
- `TrackedObject.get_thumbnail`
- `TrackedObject.get_clean_webp`
- `TrackedObject.get_img_bytes`
- `TrackedObject.write_snapshot_to_disk`
- `TrackedObject.write_thumbnail_to_disk`
- `zone_filtered`
- `TrackedObjectAttribute.get_tracking_data`: Return data saved to the object
- `TrackedObjectAttribute.find_best_object`: Find the best attribute for each object and return...

## frigate/util

### `frigate/util/audio.py`

- `_get_recordings_for_range`: Fetch one stream type's recording rows overlapping the requested...
- `get_audio_from_recording`: Extract audio from recording files between start_ts and end_ts in...
- `fix_wav_header`: Recompute the RIFF and data chunk sizes in a WAV header
- `pcm16_to_wav`: Wrap mono int16 PCM samples in a WAV container
- `stitch_transcripts`: Append *incoming* to *committed*, dropping the speech they share
- `_find_overlap`: Locate the speech *incoming* shares with the end of *committed*
- `clean_transcript`: Strip provider control markup and any preamble from a raw transcript
- `_overlap_key`: Comparison key for overlap matching
- `resolve_language`: Turn a configured language into an explicit code, or None for...

### `frigate/util/builtin.py`

- `EventsPerSecond.start`
- `EventsPerSecond.update`
- `EventsPerSecond.eps`
- `EventsPerSecond.expire_timestamps`
- `InferenceSpeed.update`
- `InferenceSpeed.current`
- `deep_merge`: :param dct1: First dict to merge :param dct2: Second dict to merge...
- `clean_camera_user_pass`: Mask URL userinfo and credential query parameters in line
- `scope_stats_for_non_admin`: Return a copy of stats limited to allowed_cameras, without process...
- `_mask_userinfo`
- `is_masked_camera_path`: Return True if path holds credentials masked by clean_camera_user_pass
- `escape_special_characters`: Cleans reserved characters to encodings for ffmpeg
- `get_ffmpeg_arg_list`: Use arg if list or convert to list format
- `get_record_segment_time`: Extract -segment_time from the camera's record output args for a stream
- `load_labels`: Loads labels from file (with or without index numbers)
- `to_relative_box`
- `create_mask`
- `process_config_query_string`
- `flatten_config_data`
- `escape_config_key_segment`: Escape dots and backslashes so they can be treated as literal key...
- `split_config_key_path`: Split a dotted config path, honoring \
- `update_yaml_file_bulk`
- `clear_orphaned_comments`: Drop stale ruamel comment tokens after a deletion empties a collection
- `update_yaml`
- `find_by_key`
- `clear_and_unlink`: clear file then unlink to avoid space retained by file descriptors
- `empty_and_close_queue`
- `generate_color_palette`
- `serialize`: Serializes a list of floats, numpy array, or single float into a...
- `deserialize`: Deserializes a compact "raw bytes" format into a list of floats
- `sanitize_float`: Replace NaN or inf with 0.0
- `has_non_finite_number`: Return True if any number in a parsed JSON value is NaN or infinite
- `cosine_similarity`
- `cosine_distance`: Returns cosine distance to match sqlite-vec's calculation

### `frigate/util/camera_cleanup.py`

- `cleanup_camera_db`: Remove all database rows for a camera
- `cleanup_camera_files`: Remove filesystem artifacts for a camera

### `frigate/util/classification.py`

- `resize_classification_image`: Resize an image to the classification model input size
- `prepare_training_dataset`: Write a copy of the dataset that is resized the same way as inference
- `write_training_metadata`: Write training metadata to a hidden file in the model's clips directory
- `read_training_metadata`: Read training metadata from the hidden file in the model's clips...
- `get_dataset_image_count`: Count the total number of images in the model's dataset directory
- `ClassificationTrainingProcess.run`
- `ClassificationTrainingProcess.__generate_representative_dataset_factory`
- `ClassificationTrainingProcess.__train_classification_model`: Train a classification model
- `kickoff_model_training`
- `collect_state_classification_examples`: Collect representative state classification examples...
- `_save_train_examples`: Replace the model's train directory with the given images
- `_select_balanced_timestamps`: Select balanced timestamps from review items
- `_extract_keyframes`: Extract keyframes from recordings at specified timestamps and crop...
- `_select_distinct_images`: Select the most visually distinct images from a set of keyframes
- `collect_object_classification_examples`: Collect representative object classification...
- `_select_balanced_events`: Select balanced events from the event list
- `_extract_event_thumbnails`: Extract a training image for each event
- `_load_event_classification_crop`: Prefer a snapshot-based object crop; fall back to a...

### `frigate/util/config.py`

- `service_is_granular_root`: Report whether FRIGATE_ROOT_SERVICES runs the given service as root
- `is_runtime_user_writable`: Report whether a path resolves inside a runtime-user-writable tree
- `_warn_ignored_ffmpeg_path`: Warn once per path; resolution runs per camera and per binary
- `is_valid_ffmpeg_path`: Check that a custom ffmpeg path has no whitespace, quotes or shell...
- `resolve_ffmpeg_path`: Resolve an ffmpeg version alias or custom path to a binary path
- `redact_credential`: Replace obj[key] with the redaction sentinel if a value is saved,...
- `parse_listen_address`: Validate a networking.listen value and rebuild it from its parsed parts
- `ipv6_listen_address`: Return the IPv6 wildcard address to add for a parsed listen value
- `find_config_file`: Return the path of the config file to use
- `_write_config`
- `migrate_frigate_config`: handle migrating the frigate config
- `migrate_014`: Handle migrating frigate config to 0.14
- `migrate_015_0`: Handle migrating frigate config to 0.15-0
- `migrate_015_1`: Handle migrating frigate config to 0.15-1
- `migrate_016_0`: Handle migrating frigate config to 0.16-0
- `migrate_017_0`: Handle migrating frigate config to 0.17-0
- `_convert_legacy_mask_to_dict`: Convert legacy mask format (str or list[str]) to new dict format
- `_migrate_birdseye_mode`: Convert a scalar Birdseye mode to an activity mode list
- `migrate_018_0`: Handle migrating frigate config to 0.18-0
- `rename_hailo_detector`: Rename the hailo8l detector, which drives every Hailo device
- `_camera_enables_transcription`: Whether a camera or one of its profiles turns audio...
- `_migrate_transcription_language`: Pin English for configs written before the language default...
- `migrate_019_0`: Handle migrating Frigate config to 0.19-0
- `migrate_models`: Merge the detectors and model keys into a single models list
- `get_relative_coordinates`
- `convert_area_to_pixels`: Convert area specification to pixels
- `StreamInfoRetriever.get_stream_info`
- `apply_section_update`: Merge an update dict into a camera config section and rebuild...

### `frigate/util/downloader.py`

- `_first_line`
- `ModelDownloader.ensure_model_files`
- `ModelDownloader._notice_scope`
- `ModelDownloader._report_failure`
- `ModelDownloader._resolve_failure`
- `ModelDownloader._send_state`
- `ModelDownloader._download_models`
- `ModelDownloader._download_files`
- `ModelDownloader.download_from_url`
- `ModelDownloader.mark_files_state`
- `ModelDownloader.wait_for_download`

### `frigate/util/env.py`

- `_rebuild`: Merge the sources into FRIGATE_ENV_VARS
- `_load_credentials_dir`: Read FRIGATE_* files from the Docker or systemd credentials directory
- `_secrets_file_path`: Locate secrets.yaml next to the config file
- `_load_secrets_file`: Read the flat FRIGATE_* map from secrets.yaml, if it exists
- `reload_sources`: Re-read the file backed sources and rebuild the namespace
- `apply_config_env_vars`: Install the environment_vars block as the lowest priority source
- `candidate_env_vars`: Resolve placeholders against a candidate config's environment_vars
- `substitute_frigate_vars`: Substitute `{FRIGATE_*}` placeholders in *value*
- `validate_env_string`
- `validate_env_vars`

### `frigate/util/ffmpeg.py`

- `stop_ffmpeg`
- `terminate_ffmpeg_stream`: Stop an ffmpeg process whose stdout is being read over a pipe
- `start_or_restart_ffmpeg`
- `inject_progress_flags`: Insert `-progress pipe:2 -nostats` immediately before the output path
- `run_ffmpeg_with_progress`: Run an ffmpeg command, streaming progress via `-progress pipe:2`

### `frigate/util/file.py`

- `get_event_thumbnail_bytes`
- `get_event_snapshot`
- `get_event_snapshot_path`
- `load_event_snapshot_image`
- `_get_event_snapshot_overlay_boxes`
- `get_event_snapshot_bytes`
- `_as_timestamp`
- `_get_event_snapshot_frame_time`
- `_get_event_snapshot_attributes`
- `_get_event_snapshot_score`
- `_get_event_snapshot_area`
- `_get_event_snapshot_estimated_speed`
- `delete_event_images`
- `delete_event_snapshot`
- `delete_event_thumbnail`
- `trim_oldest_files`: Delete the oldest training images until at most max_files remain
- `FileLock._cleanup_stale_lock`: Clean up a stale lock file if it exists and is old
- `FileLock.is_stale`: Check if the lock file is stale (older than stale_timeout)
- `FileLock.acquire`: Acquire the file lock using fcntl.flock()
- `FileLock.release`: Release the file lock

### `frigate/util/hwaccel.py`

- `_read`: Read a small file, returning None if it cannot be read
- `_intel_generation`: The Intel platform generation, or None when it cannot be determined
- `_is_raspberry_pi`
- `_has_lighter_media`
- `_intel_families`: vaapi drives every Intel GPU, qsv only those from gen8 on
- `_families`: Every family that can decode on this hardware, best first
- `_decodes`: Whether a family can decode every codec that is in use
- `_decode_hardware`: Decode capable hardware on this system, best first
- `hwaccel_options`: Get the hardware decoding this system can do
- `_recommend`: Pick the family to default to out of the ones this hardware can use
- `recommend_hwaccel`: Recommend a hardware decoding family for this system

### `frigate/util/image.py`

- `transliterate_to_latin`: Transliterate a given text to Latin
- `on_edge`
- `has_better_attr`
- `is_better_thumbnail`
- `draw_timestamp`
- `draw_box_with_label`
- `get_image_quality_params`
- `relative_box_to_absolute`
- `_format_snapshot_label`
- `draw_snapshot_bounding_boxes`
- `_get_snapshot_overlay_box_label`
- `draw_snapshot_overlay_boxes`
- `get_snapshot_bytes`
- `grab_cv2_contours`
- `is_label_printable`: Check if label is printable
- `calculate_region`
- `calculate_16_9_crop`
- `get_yuv_crop`
- `yuv_crop_and_resize`
- `yuv_to_3_channel_yuv`
- `copy_yuv_to_position`
- `get_blank_yuv_frame`: Creates a black YUV 4:2:0 frame
- `yuv_region_2_yuv`
- `yuv_region_2_rgb`
- `yuv_region_2_bgr`
- `intersection`: Return intersection box or None if boxes do not intersect
- `area`
- `intersection_over_union`
- `clipped`
- `FrameManager.create`
- `FrameManager.write`
- `FrameManager.get`
- `FrameManager.frame_times`
- `FrameManager.close`
- `FrameManager.close_camera`
- `FrameManager.delete`
- `FrameManager.cleanup`
- `UntrackedSharedMemory.__tmp_register`
- `UntrackedSharedMemory.unlink`
- `SharedMemoryFrameManager.create`
- `SharedMemoryFrameManager.write`
- `SharedMemoryFrameManager.frame_times`: Per-slot write times for a camera's frame ring,...
- `SharedMemoryFrameManager._holds`
- `SharedMemoryFrameManager.get`: Map a frame slot as an array without copying it
- `SharedMemoryFrameManager.close`
- `SharedMemoryFrameManager.close_camera`: Drop every cached mapping for a camera's frame ring...
- `SharedMemoryFrameManager.delete`
- `SharedMemoryFrameManager.cleanup`
- `create_mask`
- `add_mask`
- `run_ffmpeg_snapshot`: Run ffmpeg to extract a snapshot/image from a video source
- `get_image_from_recording`: retrieve a frame from given time in recording file
- `get_histogram`: Return a normalized 8x8x8 BGR histogram of a box in an I420 frame
- `create_thumbnail`: Return jpg thumbnail of a region of the frame
- `ensure_jpeg_bytes`: Ensure image data is jpeg bytes for genai

### `frigate/util/live_streams.py`

- `transcode_stream_name`: Return the go2rtc name of a camera's transcoded stream at one height
- `is_transcode_stream_name`: Return whether a stream name follows this camera's transcoded naming
- `is_valid_go2rtc_stream_name`: Return whether a stream name is safe to splice into a go2rtc source
- `transcode_stream_source`: Build the go2rtc ffmpeg source that transcodes a stream to H.264
- `transcode_streams`: Map each quality's go2rtc stream name to its source
- `default_transcode_source`: Return the first live stream that is not itself transcoded
- `raw_transcode_streams`: Build transcoded go2rtc streams for every enabled camera in a raw config
- `generated_transcode_streams`: Build transcoded go2rtc streams for every enabled camera
- `_go2rtc_streams_call`
- `sync_transcode_streams`: Register added or changed streams with go2rtc and remove dropped ones
- `measure_stream_bitrate`: Measure a go2rtc stream's average kbps from its local MP4 output

### `frigate/util/media.py`

- `_file_size`: Return the size of a file in bytes, or 0 if it cannot be read
- `SyncResult.to_dict`
- `remove_empty_directories`: Remove directories if they exist and are empty
- `sync_recordings`: Sync recordings between the database and disk using the SyncResult...
- `sync_event_snapshots`: Sync event snapshots - delete files not referenced by any event
- `sync_event_thumbnails`: Sync event thumbnails - delete files not referenced by any event
- `sync_review_thumbnails`: Sync review segment thumbnails - delete files not referenced by any...
- `sync_previews`: Sync preview files - delete files not referenced by any preview record
- `sync_exports`: Sync export files - delete files not referenced by any export record
- `MediaSyncResults.total_files_checked`
- `MediaSyncResults.total_orphans_found`
- `MediaSyncResults.total_bytes_reclaimed`
- `MediaSyncResults.total_orphans_deleted`
- `MediaSyncResults.to_dict`: Convert results to dictionary for API response
- `write_orphan_report`: Write a verbose orphan report file listing all orphan paths by media...
- `sync_all_media`: Sync specified media types with the database
- `async get_playback_index`: Get the video keyframe offsets (ms from segment start) and audio...
- `parse_playback_index`: Parse ffprobe packet CSV...

### `frigate/util/model.py`

- `xyxy_to_xywh_for_nms`: Convert [x1, y1, x2, y2] boxes to the [x, y, width, height] format...
- `post_process_dfine`
- `post_process_rfdetr`
- `__post_process_multipart_yolo`
- `__post_process_nms_yolo`
- `post_process_yolo`
- `post_process_yolox`
- `get_ort_providers`

### `frigate/util/object.py`

- `create_empty_regions_grid`: Create a region grid with no learned sizes
- `get_camera_regions_grid`: Build a grid of expected region sizes for a camera
- `get_cluster_region_from_grid`
- `get_region_from_grid`: Get a region for a box based on the region grid
- `is_object_filtered`
- `get_min_region_size`: Get the min region size
- `create_tensor_input`
- `box_overlaps`
- `box_inside`
- `reduce_boxes`
- `average_boxes`: Return a box that is the average of a list of boxes
- `median_of_boxes`: Return a box that is the median of a list of boxes
- `intersects_any`
- `inside_any`
- `get_cluster_boundary`
- `get_cluster_candidates`
- `get_cluster_region`
- `get_startup_regions`: Get a list of regions to run on startup
- `reduce_detections`: Take a list of detections and reduce overlaps to create a list of...

### `frigate/util/object_names.py`

- `get_categorized_object_names`: Collect every sub label name this install can attach, by...
- `_get_tracked_objects`: Get the union of objects tracked by the cameras the user can see
- `_objects_with_attribute`: Get the tracked objects that a given attribute can be recognized on
- `_lpr_enabled`
- `_face_recognition_enabled`
- `_get_face_names`: Get the names of every registered face collection
- `_get_classification_categories`: Get the categories a custom classification model can output

### `frigate/util/origin.py`

- `_hostname`
- `origin_allowed`: Return True unless a browser sent the request from a foreign origin

### `frigate/util/ownership.py`

- `get_runtime_ids`: Return (uid, gid) that services run as, or None when chown is not...
- `chown_to_runtime`: Best-effort chown of path to the runtime user

### `frigate/util/path.py`

- `sanitize_path_component`: Reduce a user supplied value to a single path component
- `is_contained_in`: Check that a path sits inside a base directory
- `safe_join`: Join user supplied parts beneath a trusted base directory
- `sanitize_contained_path`: Validate a whole user supplied path that must already sit under base
- `get_trigger_thumbnail_path`: Path of the thumbnail stored for a semantic search trigger

### `frigate/util/process.py`

- `BaseProcess.start`
- `BaseProcess.before_start`
- `BaseProcess.after_start`
- `FrigateProcess.before_start`
- `FrigateProcess.pre_run_setup`
- `FrigateProcess._setup_memray`: Setup memray profiling if enabled via environment variable
- `FrigateProcess._cleanup_memray`: Stop memray tracking and generate HTML report

### `frigate/util/recording_coverage.py`

- `recording_overlap`: Match recordings overlapping [after, before] as a bounded index range
- `_rows_query`
- `_get_rows`
- `_covering`: Find the row covering [start, end), advancing idx (rows are sorted,...
- `resolve_coverage`: Resolve the unified coverage timeline for a camera and time range
- `known_video_codecs`: Collect the known video codecs across all rows in a coverage window
- `stream_media_summary`: Summarize the most recently known media details per stream
- `coverage_spans`: Collapse intervals into contiguous spans of identical stream...
- `stream_has_audio`: Whether a stream is audio-bearing over a coverage window
- `null_audio_glitches`: Treat video-only glitch rows on audio-bearing streams as no recording
- `build_spans`: Merge coverage intervals into single-sequence spans of one row each
- `_keyframe_before`: Last stored keyframe offset at or before offset_ms
- `sequence_needs_audio`: Whether nginx-vod will require every clip in these spans to carry audio
- `plan_clip`: Plan one nginx-vod clip for a recording row trimmed to [start, end)
- `_clip_key_frames`: Clip-relative keyframe gaps and first offset for a served range
- `realized_timeline`: The exact playlist timeline a vod route will realize for a range
- `realized_timelines`: All three variant timelines for a coverage window

### `frigate/util/rknn_converter.py`

- `get_rknn_model_type`
- `is_rknn_compatible`: Check if a model is compatible with RKNN conversion
- `ensure_torch_dependencies`: Dynamically install torch dependencies if not available
- `ensure_rknn_toolkit`: Ensure RKNN toolkit is available
- `get_soc_type`: Get the SoC type from device tree
- `convert_onnx_to_rknn`: Convert ONNX model to RKNN format
- `wait_for_conversion_completion`: Wait for another process to complete the conversion
- `auto_convert_model`: Automatically convert a model to RKNN format if needed

### `frigate/util/runtime_deps.py`

- `Artifact.name`
- `RuntimeManifest.digest`
- `user_base`
- `user_site`
- `cache_dir`: The directory downloads land in, and where offline users pre-seed them
- `resolve_url`: Apply the GITHUB_ENDPOINT mirror to GitHub release URLs
- `find_tool`: Resolve a CLI tool, preferring the runtime-installed copy
- `sha256_of`
- `_usable_reason`: Why the user site must not be used, or None when it may be
- `_artifacts_for_machine`
- `_fetch`: Return a verified copy of the artifact in the cache, downloading if...
- `_stage`: Copy into the private staging dir and verify there
- `_deb_contents`: Stream the filesystem tarball inside a Debian package
- `_install_deb`: Install a Debian package's mapped files and the wheel it carries
- `_install_wheel`
- `_dest_root`
- `_mappings_for`: Every mapping a member falls under; prefixes may overlap
- `_safe_dest`
- `_write_member`
- `_write_symlink`
- `_extract_archive`: Extract mapped members into the user base and return their paths
- `_stamp_path`
- `_read_stamp`
- `_write_stamp`
- `_remove_stamped_files`
- `_is_current`
- `_add_user_site`: Put the user site on sys.path the way interpreter startup would
- `activate`: Make an installed runtime importable in the current process
- `ensure_installed`: Install the manifest into the user site unless it already is

### `frigate/util/schema.py`

- `get_config_schema`: Get the JSON schema for FrigateConfig

### `frigate/util/services.py`

- `restart_frigate`
- `print_stack`
- `listen`
- `get_cgroups_version`: Determine what version of cgroups is enabled
- `get_docker_memlimit_bytes`: Get mem limit in bytes set in docker if present
- `get_cpu_stats`: Get cpu usages for each process id
- `get_physical_interfaces`
- `get_bandwidth_stats`: Get bandwidth usages for each ffmpeg process id
- `is_vaapi_amd_driver`
- `get_amd_gpu_stats`: Get stats using radeontop
- `_resolve_intel_gpu_pdev`: Map a configured GPU hint (/dev/dri/card1, renderD128, or a PCI bus...
- `enumerate_drm_devices`: Map each PCI-attached DRM device to its bound kernel driver
- `_read_intel_drm_fdinfo`: Snapshot DRM fdinfo for every Intel client visible in /proc
- `_idle_intel_gpu_stats`: Build a 0% reading for the configured (or every) Intel GPU
- `get_intel_gpu_stats`: Get stats by reading DRM fdinfo files, bucketed per-pdev
- `get_openvino_npu_stats`: Get NPU stats using openvino
- `_read_rockchip_load`: Read a Rockchip driver's load file
- `get_rockchip_gpu_stats`: Get GPU stats using rk
- `get_rockchip_npu_stats`: Get NPU stats using rk
- `get_axcl_npu_stats`: Get NPU stats using axcl
- `get_axelera_board_temp`: Get the Axelera Metis board temperature through the SDK's axcmd tool
- `try_get_info`
- `get_nvidia_gpu_stats`
- `get_jetson_stats`
- `get_hailo_temps`: Get temperatures for Hailo devices
- `is_go2rtc_arbitrary_exec_allowed`: Read the GO2RTC_ALLOW_ARBITRARY_EXEC override from env,...
- `is_restricted_go2rtc_source`: Check if a stream source is restricted and the...
- `_is_safe_go2rtc_ffmpeg_source`: Check that an `ffmpeg:` source only uses allowlisted parameters
- `is_restricted_go2rtc_api_source`: Check if a stream source submitted through the API is...
- `_go2rtc_stream_sources`
- `_resolve_running_frigate_vars`
- `find_restricted_go2rtc_stream_changes`: Return the go2rtc streams with new sources that must...
- `find_restricted_go2rtc_exec_changes`: Return the go2rtc exec-related keys added or changed...
- `apply_go2rtc_ffmpeg_config`: Set go2rtc's ffmpeg binary and exec allowlist for startup
- `ffprobe_stream`: Run ffprobe on stream
- `parse_keyframe_packets`: Parse ffprobe CSV `pts_time,flags` output
- `classify_keyframe_gaps`: Classify keyframe spacing for recording suitability
- `async analyze_record_keyframes`: Probe a stream for ~`window` seconds and classify its...
- `vainfo_hwaccel`: Run vainfo
- `get_nvidia_driver_info`: Get general hardware info for nvidia GPU
- `auto_detect_hwaccel`: Detect hwaccel args by default
- `async get_video_properties`
- `process_logs`
- `set_file_limit`
- `get_fs_type`
- `calculate_shm_requirements`

### `frigate/util/time.py`

- `get_normalized_tz_name`: Return the canonical name for a case-insensitive IANA timezone
- `get_tz_modifiers`
- `get_tomorrow_at_time`: Returns the datetime of the following day at 2am
- `is_current_hour`: Returns if timestamp is in the current UTC hour
- `_utc_offset`
- `_find_transition`: Bisect (lo, hi] to the second where the UTC offset first differs...
- `get_dst_transitions`: Find DST transition points and return time periods with consistent...

### `frigate/util/velocity.py`

- `order_points_clockwise`: Ensure points are sorted in clockwise order starting from the top...
- `create_ground_plane`: Create a ground plane that accounts for perspective distortion using...
- `calculate_real_world_speed`: Calculate the real-world speed of a tracked object, accounting...

## frigate/video

### `frigate/video/detect.py`

- `CameraTracker.run`
- `detect`
- `process_frames`

### `frigate/video/ffmpeg.py`

- `capture_frames`
- `RoleStatus.send`: Publish a changed status or resend it after the configured interval
- `CameraWatchdog._role_status`
- `CameraWatchdog._send_roles_offline`: Send offline status for each role of a restarted ffmpeg...
- `CameraWatchdog._reset_segment_times`
- `CameraWatchdog._grant_restart_grace`
- `CameraWatchdog._stream_staleness`: Return why the stream's segments are stale, or None if...
- `CameraWatchdog._no_frames_received`: Return True if the capture thread hasn't started a new...
- `CameraWatchdog._recorded_streams`: Record stream types the given roles cover that are...
- `CameraWatchdog._check_config_updates`: Check for config updates and return the update dict
- `CameraWatchdog._update_enabled_state`: Fetch the latest config and update enabled state
- `CameraWatchdog.reset_capture_thread`
- `CameraWatchdog.run`
- `CameraWatchdog.start_ffmpeg_detect`
- `CameraWatchdog.start_all_ffmpeg`: Start all ffmpeg processes (detection and others)
- `CameraWatchdog.stop_all_ffmpeg`: Stop all ffmpeg processes (detection and others)
- `CameraCaptureRunner.run`
- `CameraCapture.run`

## generate_analytics_schema.py

### `generate_analytics_schema.py`

- `render`: The JSON Schema for the current report models
- `main`: Write or check the schema file; returns the process exit code

## generate_api_auth_spec.py

### `generate_api_auth_spec.py`

- `build_app`: Build a bare app with every router mounted
- `read_exempt_rules`: Read the admin-exemption lists straight from the auth dependency closure
- `_first_segment`
- `_route_markers`: Return the set of recognized auth markers on a route's dependencies
- `_handler_enforces_camera`: True if the route handler calls require_camera_access in its body
- `classify_route`: Resolve the effective access level for a route
- `_classify_base`: Resolve the access level from route-level dependencies and exempt rules
- `build_access_map`: Map (path, lowercase method) -> classification details
- `security_for`: Build the OpenAPI ``security`` value for an access level
- `required_role_value`
- `annotate_description`
- `base_document`: Apply the docs pipeline post-processing with a stable top-level order
- `enrich`: Add security schemes and per-operation auth metadata in place
- `strip_volatile_defaults`: Remove epoch-like numeric ``default`` values so the export is stable
- `to_block_scalars`: Recursively render multi-line strings as literal block scalars
- `_iter_refs`
- `validate`: Structural sanity checks on the generated document
- `render`: Serialize the spec to the canonical YAML string (with the header)
- `build_spec`
- `main`
- `_check`
- `_report`

## generate_config_translations.py

### `generate_config_translations.py`

- `get_field_translations`: Extract title and description from a Pydantic field
- `extract_translations_from_schema`: Recursively extract translations (titles and descriptions)...
- `generate_section_translation`: Generate translation structure for a config section using its...
- `main`: Main function to generate config translations

## migrations

### `migrations/001_create_events_table.py`

- `migrate`
- `rollback`

### `migrations/002_add_clip_snapshot.py`

- `migrate`
- `rollback`

### `migrations/003_create_recordings_table.py`

- `migrate`
- `rollback`

### `migrations/004_add_bbox_region_area.py`

- `migrate`
- `rollback`

### `migrations/005_make_end_time_nullable.py`

- `migrate`
- `rollback`

### `migrations/006_add_motion_active_objects.py`

- `migrate`
- `rollback`

### `migrations/007_add_retain_indefinitely.py`

- `migrate`
- `rollback`

### `migrations/008_add_sub_label.py`

- `migrate`
- `rollback`

### `migrations/009_add_object_filter_ratio.py`

- `migrate`
- `rollback`

### `migrations/010_add_plus_image_id.py`

- `migrate`
- `rollback`

### `migrations/011_update_indexes.py`

- `migrate`
- `rollback`

### `migrations/012_add_segment_size.py`

- `migrate`
- `rollback`

### `migrations/013_create_timeline_table.py`

- `migrate`
- `rollback`

### `migrations/014_event_updates_for_fp.py`

- `migrate`
- `rollback`

### `migrations/015_event_refactor.py`

- `migrate`
- `rollback`

### `migrations/016_sublabel_increase.py`

- `migrate`
- `rollback`

### `migrations/017_update_indexes.py`

- `migrate`
- `rollback`

### `migrations/018_add_dbfs.py`

- `migrate`
- `rollback`

### `migrations/019_create_regions_table.py`

- `migrate`
- `rollback`

### `migrations/020_update_index_recordings.py`

- `migrate`
- `rollback`

### `migrations/021_create_previews_table.py`

- `migrate`
- `rollback`

### `migrations/022_create_review_segment_table.py`

- `migrate`
- `rollback`

### `migrations/023_add_regions.py`

- `migrate`
- `rollback`

### `migrations/024_create_export_table.py`

- `migrate`
- `rollback`

### `migrations/025_create_user_table.py`

- `migrate`
- `rollback`

### `migrations/026_add_notification_tokens.py`

- `migrate`
- `rollback`

### `migrations/027_create_explore_index.py`

- `migrate`
- `rollback`

### `migrations/028_optional_event_thumbnail.py`

- `migrate`
- `rollback`

### `migrations/029_add_user_role.py`

- `migrate`
- `rollback`

### `migrations/030_create_user_review_status.py`

- `migrate`
- `rollback`

### `migrations/031_create_trigger_table.py`

- `migrate`
- `rollback`

### `migrations/032_add_password_changed_at.py`

- `migrate`
- `rollback`

### `migrations/033_create_export_case_table.py`

- `migrate`
- `rollback`

### `migrations/034_add_export_case_to_exports.py`

- `migrate`
- `rollback`

### `migrations/035_add_motion_heatmap.py`

- `migrate`
- `rollback`

### `migrations/036_add_recordings_stream_metadata.py`

- `migrate`
- `rollback`

### `migrations/037_add_recordings_stream_index.py`

- `migrate`
- `rollback`

### `migrations/038_create_notices.py`

- `migrate`
- `rollback`

### `migrations/039_add_perf_indexes.py`

- `migrate`
- `rollback`

### `migrations/040_add_recordings_audio_duration.py`

- `migrate`
- `rollback`

### `migrations/041_remove_retain_indefinitely.py`

- `migrate`
- `rollback`

## web

### `web/i18next.config.ts`

- `ignoreDynamicNamespaceKeys`: Plugin to remove false positive keys generated by dynamic...

## web/src

### `web/src/App.tsx`

- `App`
- `DefaultAppView`
- `SafeAppView`

### `web/src/api/WsProvider.tsx`

- `WsProvider`

### `web/src/api/auth-redirect.ts`

- `isRedirectingToLogin`
- `setRedirectingToLogin`
- `getLoginUrl`
- `getPostLoginUrl`

### `web/src/api/index.tsx`

- `ApiProvider`
- `WsWithConfig`
- `useApiHost`

### `web/src/api/ws.ts`

- `resetWsStore`
- `processWsMessage`
- `applyTopicUpdate`
- `subscribeWsTopic`
- `getWsTopicValue`
- `invalidateCameraActivityCache`
- `requestCameraActivityResync`
- `applyCameraActivity`
- `useWsUpdate`
- `useWs`
- `useEnabledState`
- `useDetectState`
- `useRecordingsState`
- `useSnapshotsState`
- `useAudioState`
- `useAudioTranscriptionState`
- `useAutotrackingState`
- `useAlertsState`
- `useDetectionsState`
- `useObjectDescriptionState`
- `useReviewDescriptionState`
- `useMotionMaskState`
- `useObjectMaskState`
- `useZoneState`
- `usePtzCommand`
- `useRestart`
- `useFrigateEvents`
- `useAudioDetections`
- `useFrigateReviews`
- `useFrigateStats`
- `useInitialCameraState`
- `useModelState`
- `useEmbeddingsReindexProgress`
- `useAudioTranscriptionProcessState`
- `useBirdseyeLayout`
- `useMotionActivity`
- `useAudioActivity`
- `useAudioLiveTranscription`
- `useMotionThreshold`
- `useMotionContourArea`
- `useImproveContrast`
- `useTrackedObjectUpdate`
- `useNotifications`
- `useNotificationSuspend`
- `useNotificationTest`
- `useTriggers`
- `useJobStatus`
- `useWsMessageSubscribe`

### `web/src/components/ErrorBoundaries.tsx`

- `messageOf`
- `isStaleAsset`
- `crashReport`: Version goes first so a pasted report is triageable on its own
- `reloadPage`
- `PagePanel`
- `ChromeNotice`: Corner strip, so failed chrome never sits on top of the page content
- `ChromeErrorBoundary`: Guards the sidebar, status bar, and bottom bar as one unit
- `LazyPage`: Suspense for a lazily loaded page, plus the recovery panel it needs...

### `web/src/components/Logo.tsx`

- `Logo`

### `web/src/components/StatusMessageList.tsx`

- `StatusMessageItem`: One status bar message, a link when it has one
- `StatusMessageList`: Status bar messages stacked one per line

### `web/src/components/Statusbar.tsx`

- `Statusbar`
- `StatusMessagesPopover`: The most severe message and a count of the rest, which open the full...

### `web/src/components/Wrapper.tsx`

- `Wrapper`

### `web/src/components/audio/AudioLevelGraph.tsx`

- `AudioLevelGraph`

### `web/src/components/auth/AuthForm.tsx`

- `UserAuthForm`

### `web/src/components/auth/ProtectedRoute.tsx`

- `ProtectedRoute`

### `web/src/components/button/DownloadVideoButton.tsx`

- `DownloadVideoButton`

### `web/src/components/camera/AutoUpdatingCameraImage.tsx`

- `AutoUpdatingCameraImage`

### `web/src/components/camera/CameraImage.tsx`

- `CameraImage`

### `web/src/components/camera/ConnectionQualityIndicator.tsx`

- `ConnectionQualityIndicator`

### `web/src/components/camera/DebugCameraImage.tsx`

- `DebugCameraImage`
- `DebugSettings`

### `web/src/components/camera/ResizingCameraImage.tsx`

- `CameraImage`

### `web/src/components/card/AnimatedEventCard.tsx`

- `AnimatedEventCard`

### `web/src/components/card/ClassificationCard.tsx`

- `GroupedClassificationCard`

### `web/src/components/card/EmptyCard.tsx`

- `EmptyCard`

### `web/src/components/card/ExportCard.tsx`

- `CaseCard`
- `ExportCard`
- `ActiveExportJobCard`

### `web/src/components/card/ReviewCard.tsx`

- `ReviewCard`

### `web/src/components/card/SearchThumbnail.tsx`

- `SearchThumbnail`

### `web/src/components/card/SearchThumbnailFooter.tsx`

- `SearchThumbnailFooter`

### `web/src/components/card/SettingsGroupCard.tsx`

- `SettingsGroupCard`
- `SplitCardRow`

### `web/src/components/chat/ChatAttachmentChip.tsx`

- `ChatAttachmentChip`: Small horizontal chip rendering an event as an "attachment": a...

### `web/src/components/chat/ChatComposer.tsx`

- `ChatComposer`

### `web/src/components/chat/ChatEventThumbnailsRow.tsx`

- `ChatEventThumbnailsRow`: Horizontal scroll row of event thumbnail images for chat

### `web/src/components/chat/ChatMessage.tsx`

- `isSameOrigin`
- `formatTokens`
- `formatRate`
- `MessageBubble`

### `web/src/components/chat/ChatPaperclipButton.tsx`

- `ChatPaperclipButton`: Paperclip button with a popover for picking an event to attach

### `web/src/components/chat/ChatQuickReplies.tsx`

- `ChatQuickReplies`: Row of pill buttons shown in the composer while an attachment is pending

### `web/src/components/chat/ChatSettings.tsx`

- `ChatSettings`

### `web/src/components/chat/ChatStartingState.tsx`

- `ChatStartingState`

### `web/src/components/chat/ReasoningBubble.tsx`

- `ReasoningBubble`

### `web/src/components/chat/ToolApprovalCard.tsx`

- `ToolApprovalCard`: Prompt shown when the assistant wants to run a state-changing tool

### `web/src/components/chat/ToolCallBubble.tsx`

- `ToolCallBubble`

### `web/src/components/chat/ToolCallsGroup.tsx`

- `ToolCallsGroup`
- `ToolCallRow`

### `web/src/components/classification/ClassificationModelEditDialog.tsx`

- `ClassificationModelEditDialog`

### `web/src/components/classification/ClassificationModelWizardDialog.tsx`

- `wizardReducer`
- `ClassificationModelWizardDialog`

### `web/src/components/classification/wizard/Step1NameAndDefine.tsx`

- `Step1NameAndDefine`

### `web/src/components/classification/wizard/Step2StateArea.tsx`

- `Step2StateArea`

### `web/src/components/classification/wizard/Step3ChooseExamples.tsx`

- `Step3ChooseExamples`

### `web/src/components/config-form/ConfigFieldMessage.tsx`

- `SeverityIcon`
- `ConfigFieldMessage`

### `web/src/components/config-form/ConfigForm.tsx`

- `hasSchemaProperties`
- `hasSchemaAdditionalProperties`
- `isPathKey`
- `splitUiSchemaOverrides`
- `applyUiSchemaPathOverrides`
- `applyLayoutGridFieldDefaults`
- `ConfigForm`

### `web/src/components/config-form/ConfigMessageBanner.tsx`

- `SeverityIcon`
- `ConfigMessageBanner`

### `web/src/components/config-form/section-configs/detect.ts`

- `hideSceneWithoutChoice`

### `web/src/components/config-form/section-configs/ffmpeg.ts`

- `ffmpegArgsWidget`
- `recordSubArgsWidget`

### `web/src/components/config-form/section-validations/detect.ts`

- `validateDetectDimensions`

### `web/src/components/config-form/section-validations/ffmpeg.ts`

- `hasValue`
- `validateFfmpegInputRoles`

### `web/src/components/config-form/section-validations/index.ts`

- `getSectionValidation`

### `web/src/components/config-form/section-validations/models.ts`

- `defaultModelPath`: The model the backend loads for a detector when no path is configured
- `normalizeModelPath`: Collapse `//`, `.`, and `..` so spellings of one file path compare...
- `validateModelScenes`: A camera that names no scene runs the model whose scene is `default`

### `web/src/components/config-form/section-validations/proxy.ts`

- `validateProxyRoleHeader`

### `web/src/components/config-form/sectionExtras/AnalyticsPreview.tsx`

- `AnalyticsPreview`

### `web/src/components/config-form/sectionExtras/BirdseyeCameraReorder.tsx`

- `BirdseyeCameraReorder`
- `SaveStatusIndicator`
- `BirdseyeCameraRow`

### `web/src/components/config-form/sectionExtras/CameraReviewClassification.tsx`

- `getRequiredZones`
- `CameraReviewClassification`

### `web/src/components/config-form/sectionExtras/CameraReviewStatusToggles.tsx`

- `CameraReviewStatusToggles`

### `web/src/components/config-form/sectionExtras/NotificationsSettingsExtras.tsx`

- `NotificationsSettingsExtras`
- `CameraNotificationSwitch`

### `web/src/components/config-form/sectionExtras/ProxyRoleMap.tsx`

- `ProxyRoleMap`

### `web/src/components/config-form/sectionExtras/SemanticSearchReindex.tsx`

- `SemanticSearchReindex`

### `web/src/components/config-form/sectionPages.ts`

- `settingsLink`

### `web/src/components/config-form/sections/BaseSection.tsx`

- `objectShape`
- `ConfigSection`

### `web/src/components/config-form/sections/CameraOverridesBadge.tsx`

- `groupDeltasBySource`
- `CameraEntry`
- `CameraOverridesBadge`

### `web/src/components/config-form/sections/ConfigSectionTemplate.tsx`

- `ConfigSectionTemplate`

### `web/src/components/config-form/sections/GlobalOverridesBadge.tsx`

- `GlobalOverridesBadge`

### `web/src/components/config-form/sections/OverrideDeltaPopover.tsx`

- `OverrideDeltaPopover`: Shared popover layout for "this scope overrides these fields" badges...

### `web/src/components/config-form/sections/ProfileOverridesBadge.tsx`

- `ProfileOverridesBadge`

### `web/src/components/config-form/sections/section-special-cases.ts`

- `isSpecialCaseSection`: Check if a section requires special case handling
- `modifySchemaForSection`: Modify schema for sections that need defaults stripped or other...
- `modifyDetectSchema`
- `buildAttributeFilterSchema`: Build a stripped FilterConfig schema for tracked attribute...
- `modifyObjectsSchema`
- `getEffectiveDefaultsForSection`: Get effective defaults for sections with special schema patterns
- `synthesizeMissingFilters`: Add default filter entries for any label in the section's list...
- `sanitizeOverridesForSection`: Sanitize overrides payloads for section-specific quirks

### `web/src/components/config-form/sections/useOverrideFieldLabel.ts`

- `useOverrideFieldLabel`: Resolve a translated label for a config field path within a section,...

### `web/src/components/config-form/theme/components/index.tsx`

- `AddPropertyButton`: Add property button for RJSF objects with additionalProperties
- `MapKeyInput`: Text input for the key of a map entry (e.g
- `AdvancedCollapsible`: Collapsible section for advanced form fields

### `web/src/components/config-form/theme/fields/CameraInputsField.tsx`

- `asInputList`
- `getItemSchema`
- `getItemProperties`
- `hasDetectRole`
- `hasHwaccelValue`
- `normalizeNonDetectHwaccel`
- `CameraInputsField`

### `web/src/components/config-form/theme/fields/DictAsYamlField.tsx`

- `formatYaml`
- `parseYaml`
- `DictAsYamlField`

### `web/src/components/config-form/theme/fields/HardwarePicker.tsx`

- `HardwarePicker`

### `web/src/components/config-form/theme/fields/KnownPlatesField.tsx`

- `PlateCombobox`: Plate entry that doubles as a picker for plates Frigate has already...
- `KnownPlatesField`

### `web/src/components/config-form/theme/fields/LayoutGridField.tsx`

- `isObjectLikeElement`
- `GridLayoutObjectFieldTemplate`
- `LayoutGridField`

### `web/src/components/config-form/theme/fields/LiveStreamsField.tsx`

- `rateValue`
- `StreamValueCombobox`
- `StreamRow`
- `LiveStreamsField`

### `web/src/components/config-form/theme/fields/LiveTranscodeField.tsx`

- `heightOptions`
- `LiveTranscodeField`

### `web/src/components/config-form/theme/fields/ModelSourcePicker.tsx`

- `plusModelId`: The Frigate+ model id a path refers to, if it is a Frigate+ path at all
- `ModelSourcePicker`

### `web/src/components/config-form/theme/fields/ModelsField.tsx`

- `editableFields`: The fields a model can edit
- `detectorForModel`: The detector a model runs on, which is the prefix of its device strings
- `asModelList`
- `getItemSchema`
- `getItemProperties`
- `ModelsField`

### `web/src/components/config-form/theme/fields/ReplaceRulesField.tsx`

- `getItemSchema`
- `getPropertyTitle`
- `ReplaceRulesField`

### `web/src/components/config-form/theme/fields/StreamSourceSelector.tsx`

- `Go2rtcStreamCombobox`
- `StreamSourceSelector`

### `web/src/components/config-form/theme/fields/nullableUtils.ts`

- `isNullableUnionSchema`: Checks if a schema is anyOf/oneOf with exactly [Type, null]
- `isSimpleNullableField`: Backwards-compatible alias for nullable fields
- `getNonNullSchema`: Get the non-null schema from an anyOf containing [Type, null]

### `web/src/components/config-form/theme/fields/streamSource.ts`

- `buildRestreamPath`: Build the restream input path for a given go2rtc stream name
- `parseRestreamStreamName`: Extract the go2rtc stream name from a restream input path

### `web/src/components/config-form/theme/templates/ArrayFieldItemTemplate.tsx`

- `ArrayFieldItemTemplate`: Custom ArrayFieldItemTemplate to ensure array item content uses full...

### `web/src/components/config-form/theme/templates/ArrayFieldTemplate.tsx`

- `ArrayFieldTemplate`

### `web/src/components/config-form/theme/templates/BaseInputTemplate.tsx`

- `BaseInputTemplate`

### `web/src/components/config-form/theme/templates/DescriptionFieldTemplate.tsx`

- `DescriptionFieldTemplate`

### `web/src/components/config-form/theme/templates/ErrorListTemplate.tsx`

- `parsePropertyPath`
- `resolveSchemaNodeForPath`
- `ErrorListTemplate`

### `web/src/components/config-form/theme/templates/FieldTemplate.tsx`

- `_isArrayItemInAdditionalProperty`
- `FieldTemplate`

### `web/src/components/config-form/theme/templates/MultiSchemaFieldTemplate.tsx`

- `MultiSchemaFieldTemplate`: Custom MultiSchemaFieldTemplate that: 1

### `web/src/components/config-form/theme/templates/ObjectFieldTemplate.tsx`

- `ObjectFieldTemplate`

### `web/src/components/config-form/theme/templates/TitleFieldTemplate.tsx`

- `TitleFieldTemplate`

### `web/src/components/config-form/theme/templates/WrapIfAdditionalTemplate.tsx`

- `WrapIfAdditionalTemplate`

### `web/src/components/config-form/theme/utils/fieldSizing.ts`

- `getSizedFieldClassName`

### `web/src/components/config-form/theme/utils/i18n.ts`

- `buildTranslationPath`: Build the i18n translation key path for nested fields using the...
- `resolveConfigTranslation`: Resolve a translated label or description for a config form field
- `getFilterObjectLabel`: Extract the filter object label from a path containing "filters" segment
- `humanizeKey`: Convert snake_case string to Title Case with spaces
- `getDomainFromNamespace`: Extract domain name from an i18n namespace string

### `web/src/components/config-form/theme/utils/inputMode.ts`

- `getNumericInputMode`: Derive the on-screen keyboard hint for a schema field

### `web/src/components/config-form/theme/utils/overrides.ts`

- `getOverrideAtPath`
- `normalizeOverridePath`
- `hasOverrideAtPath`
- `deepNormalizeValue`: Deep normalization for form data comparison
- `normalizeFieldValue`: Shallow normalization for individual field values
- `isSubtreeModified`: Check whether a subtree of form data has been modified relative to...

### `web/src/components/config-form/theme/widgets/ArrayAsTextWidget.tsx`

- `arrayToText`
- `textToArray`
- `ArrayAsTextWidget`

### `web/src/components/config-form/theme/widgets/AudioLabelSwitchesWidget.tsx`

- `extractListenLabels`
- `getEnabledAudioLabels`
- `getAudioLabelDisplayName`
- `AudioLabelSwitchesWidget`

### `web/src/components/config-form/theme/widgets/AudioTranscriptionModelSizeWidget.tsx`

- `AudioTranscriptionModelSizeWidget`

### `web/src/components/config-form/theme/widgets/AudioTranscriptionModelWidget.tsx`

- `AudioTranscriptionModelWidget`

### `web/src/components/config-form/theme/widgets/BirdseyeModesWidget.tsx`

- `getBirdseyeModes`
- `getBirdseyeModeLabel`
- `BirdseyeModesWidget`

### `web/src/components/config-form/theme/widgets/CameraPathWidget.tsx`

- `getInputIndexFromWidgetId`
- `CameraPathWidget`

### `web/src/components/config-form/theme/widgets/CheckboxWidget.tsx`

- `CheckboxWidget`

### `web/src/components/config-form/theme/widgets/ColorWidget.tsx`

- `ColorWidget`

### `web/src/components/config-form/theme/widgets/DefaultRoleWidget.tsx`

- `DefaultRoleWidget`

### `web/src/components/config-form/theme/widgets/FfmpegArgsWidget.tsx`

- `getPresetOptions`
- `resolveMode`
- `normalizeManualText`
- `FfmpegArgsWidget`

### `web/src/components/config-form/theme/widgets/GenAIBackedModelSizeWidget.tsx`

- `GenAIBackedModelSizeWidget`

### `web/src/components/config-form/theme/widgets/GenAIBackedModelWidget.tsx`

- `GenAIBackedModelWidget`

### `web/src/components/config-form/theme/widgets/GenAIModelWidget.tsx`

- `getProviderKey`: Extract the provider config entry name from the RJSF widget id
- `GenAIModelWidget`

### `web/src/components/config-form/theme/widgets/GenAIRolesWidget.tsx`

- `normalizeValue`
- `getString`
- `getEntry`
- `getProviderKey`
- `GenAIRolesWidget`

### `web/src/components/config-form/theme/widgets/InputRolesWidget.tsx`

- `normalizeValue`
- `InputRolesWidget`

### `web/src/components/config-form/theme/widgets/NumberWidget.tsx`

- `NumberWidget`

### `web/src/components/config-form/theme/widgets/ObjectLabelSwitchesWidget.tsx`

- `collectLabelmapLabels`
- `getLabelmapLabels`
- `extractTrackLabels`
- `getObjectLabels`
- `getObjectLabelDisplayName`
- `ObjectLabelSwitchesWidget`

### `web/src/components/config-form/theme/widgets/OnvifProfileWidget.tsx`

- `OnvifProfileWidget`

### `web/src/components/config-form/theme/widgets/OptionalFieldWidget.tsx`

- `OptionalFieldWidget`

### `web/src/components/config-form/theme/widgets/PTZPresetsWidget.tsx`

- `PTZPresetsWidget`

### `web/src/components/config-form/theme/widgets/PasswordWidget.tsx`

- `PasswordWidget`

### `web/src/components/config-form/theme/widgets/RangeWidget.tsx`

- `RangeWidget`

### `web/src/components/config-form/theme/widgets/ReviewLabelSwitchesWidget.tsx`

- `getReviewLabels`
- `getReviewLabelDisplayName`
- `ReviewLabelSwitchesWidget`

### `web/src/components/config-form/theme/widgets/SelectWidget.tsx`

- `SelectWidget`

### `web/src/components/config-form/theme/widgets/SemanticSearchModelSizeWidget.tsx`

- `SemanticSearchModelSizeWidget`

### `web/src/components/config-form/theme/widgets/SemanticSearchModelWidget.tsx`

- `SemanticSearchModelWidget`

### `web/src/components/config-form/theme/widgets/SwitchWidget.tsx`

- `SwitchWidget`

### `web/src/components/config-form/theme/widgets/SwitchesWidget.tsx`

- `normalizeValue`
- `SwitchesWidget`: Generic switches widget for selecting from any list of entities...

### `web/src/components/config-form/theme/widgets/TagsWidget.tsx`

- `TagsWidget`

### `web/src/components/config-form/theme/widgets/TextWidget.tsx`

- `TextWidget`

### `web/src/components/config-form/theme/widgets/TextareaWidget.tsx`

- `TextareaWidget`

### `web/src/components/config-form/theme/widgets/TimezoneSelectWidget.tsx`

- `getTimezoneList`
- `TimezoneSelectWidget`

### `web/src/components/config-form/theme/widgets/ZoneSwitchesWidget.tsx`

- `getZoneNames`
- `getZoneDisplayName`
- `ZoneSwitchesWidget`

### `web/src/components/dynamic/CameraFeatureToggle.tsx`

- `CameraFeatureToggle`

### `web/src/components/dynamic/NewReviewData.tsx`

- `NewReviewData`

### `web/src/components/filter/CalendarFilterButton.tsx`

- `CalendarFilterButton`
- `CalendarRangeFilterButton`

### `web/src/components/filter/CameraGroupSelector.tsx`

- `CameraGroupSelector`
- `NewGroupDialog`
- `EditGroupDialog`
- `CameraGroupRow`
- `CameraGroupEdit`

### `web/src/components/filter/CamerasFilterButton.tsx`

- `CamerasFilterButton`
- `CamerasFilterContent`

### `web/src/components/filter/ExportActionGroup.tsx`

- `ExportActionGroup`

### `web/src/components/filter/ExportFilterGroup.tsx`

- `ExportFilterGroup`

### `web/src/components/filter/FilterSwitch.tsx`

- `FilterSwitch`

### `web/src/components/filter/LogSettingsButton.tsx`

- `LogSettingsButton`
- `GeneralFilterContent`

### `web/src/components/filter/MotionRegionFilterGrid.tsx`

- `MotionRegionFilterGrid`

### `web/src/components/filter/ReviewActionGroup.tsx`

- `ReviewActionGroup`

### `web/src/components/filter/ReviewFilterGroup.tsx`

- `ReviewFilterGroup`
- `ShowReviewFilter`
- `GeneralFilterButton`
- `GeneralFilterContent`
- `ShowMotionOnlyButton`

### `web/src/components/filter/SearchActionGroup.tsx`

- `SearchActionGroup`

### `web/src/components/filter/SearchFilterGroup.tsx`

- `SearchFilterGroup`
- `GeneralFilterButton`
- `GeneralFilterContent`
- `SortTypeButton`
- `SortTypeContent`

### `web/src/components/filter/ZoneMaskFilter.tsx`

- `ZoneMaskFilterButton`
- `GeneralFilterContent`

### `web/src/components/graph/CombinedStorageGraph.tsx`

- `CombinedStorageGraph`

### `web/src/components/graph/LineGraph.tsx`

- `CameraLineGraph`
- `EventsPerSecondsLineGraph`

### `web/src/components/graph/StorageGraph.tsx`

- `StorageGraph`

### `web/src/components/graph/SystemGraph.tsx`

- `ThresholdBarGraph`

### `web/src/components/health/HardwarePane.tsx`

- `Card`
- `InlineAction`
- `Group`
- `StreamsGroup`: Stream checks live here: the check sits next to its result
- `HardwareHeading`
- `HardwarePane`

### `web/src/components/health/HardwareStatusRow.tsx`

- `HardwareStatusRow`

### `web/src/components/health/HealthProblemRow.tsx`

- `RowAction`
- `HealthProblemRow`

### `web/src/components/health/NoticeFilterButton.tsx`

- `NoticeFilterButton`

### `web/src/components/health/NoticesPane.tsx`

- `NoticesPane`

### `web/src/components/health/StatusBarNotices.tsx`

- `StatusBarNotices`: The count of shown Notices rows, shown before the status bar's...

### `web/src/components/icons/IconPicker.tsx`

- `IconPicker`
- `IconRenderer`

### `web/src/components/icons/LiveIcons.tsx`

- `LiveGridIcon`
- `LiveListIcon`

### `web/src/components/icons/SkunkIcon.tsx`

- `SkunkIcon`: Skunk silhouette for the `skunk` object label

### `web/src/components/indicators/CameraActivityIndicator.tsx`

- `CameraActivityIndicator`

### `web/src/components/indicators/Chip.tsx`

- `Chip`
- `LogChip`

### `web/src/components/indicators/ImageLoadingIndicator.tsx`

- `ImageLoadingIndicator`

### `web/src/components/indicators/RestartRequiredIndicator.tsx`

- `RestartRequiredIndicator`

### `web/src/components/indicators/RuntimeOverrideIndicator.tsx`

- `RuntimeOverrideIndicator`: Field-level companion to the section override badges

### `web/src/components/indicators/StepIndicator.tsx`

- `StepIndicator`

### `web/src/components/indicators/activity-indicator.tsx`

- `ActivityIndicator`

### `web/src/components/input/DeleteSearchDialog.tsx`

- `DeleteSearchDialog`

### `web/src/components/input/ImageEntry.tsx`

- `ImageEntry`

### `web/src/components/input/InputWithTags.tsx`

- `InputWithTags`

### `web/src/components/input/NameAndIdFields.tsx`

- `NameAndIdFields`

### `web/src/components/input/SaveSearchDialog.tsx`

- `SaveSearchDialog`

### `web/src/components/input/TextEntry.tsx`

- `TextEntry`

### `web/src/components/menu/AccountSettings.tsx`

- `AccountSettings`

### `web/src/components/menu/CommandMenu.tsx`

- `CommandMenu`: Search box over pages, cameras, camera groups, settings sections and...

### `web/src/components/menu/GeneralSettings.tsx`

- `GeneralSettings`

### `web/src/components/menu/LiveContextMenu.tsx`

- `LiveContextMenu`

### `web/src/components/menu/SearchResultActions.tsx`

- `SearchResultActions`

### `web/src/components/mobile/MobilePage.tsx`

- `MobilePage`
- `MobilePageTrigger`
- `MobilePagePortal`
- `MobilePageContent`
- `MobilePageHeader`
- `MobilePageTitle`
- `MobilePageDescription`

### `web/src/components/mobile/OverflowStrip.tsx`

- `OverflowStrip`

### `web/src/components/navigation/Bottombar.tsx`

- `Bottombar`
- `StatusAlertNav`

### `web/src/components/navigation/NavItem.tsx`

- `NavItem`

### `web/src/components/navigation/Redirect.tsx`

- `Redirect`

### `web/src/components/navigation/Sidebar.tsx`

- `Sidebar`

### `web/src/components/overlay/ActionsDropdown.tsx`

- `ActionsDropdown`

### `web/src/components/overlay/CameraInfoDialog.tsx`

- `CameraInfoDialog`

### `web/src/components/overlay/ClassificationSelectionDialog.tsx`

- `ClassificationSelectionDialog`

### `web/src/components/overlay/CreateRoleDialog.tsx`

- `CreateRoleDialog`

### `web/src/components/overlay/CreateTriggerDialog.tsx`

- `CreateTriggerDialog`

### `web/src/components/overlay/CreateUserDialog.tsx`

- `CreateUserDialog`

### `web/src/components/overlay/CustomTimeSelector.tsx`

- `CustomTimeSelector`

### `web/src/components/overlay/DebugDrawingLayer.tsx`

- `DebugDrawingLayer`

### `web/src/components/overlay/DebugReplayConfigSheet.tsx`

- `DebugReplayConfigSheet`

### `web/src/components/overlay/DebugReplayDialog.tsx`

- `DebugReplayContent`
- `DebugReplayDialog`
- `SaveDebugReplayOverlay`

### `web/src/components/overlay/DeleteRoleDialog.tsx`

- `DeleteRoleDialog`

### `web/src/components/overlay/DeleteTriggerDialog.tsx`

- `DeleteTriggerDialog`

### `web/src/components/overlay/DeleteUserDialog.tsx`

- `DeleteUserDialog`

### `web/src/components/overlay/EditRoleCamerasDialog.tsx`

- `EditRoleCamerasDialog`

### `web/src/components/overlay/ExportDialog.tsx`

- `ExportDialog`
- `ExportContent`
- `ExportPreviewDialog`

### `web/src/components/overlay/FaceSelectionDialog.tsx`

- `FaceSelectionDialog`

### `web/src/components/overlay/GPUInfoDialog.tsx`

- `GPUInfoDialog`

### `web/src/components/overlay/ImagePicker.tsx`

- `ImagePicker`

### `web/src/components/overlay/ImageShadowOverlay.tsx`

- `ImageShadowOverlay`

### `web/src/components/overlay/KeyframeAnalysisSection.tsx`

- `KeyframeAnalysisSection`
- `Row`

### `web/src/components/overlay/LogInfoDialog.tsx`

- `LogInfoDialog`
- `useHelpfulLinks`

### `web/src/components/overlay/MobileCameraDrawer.tsx`

- `MobileCameraDrawer`

### `web/src/components/overlay/MobileReviewSettingsDrawer.tsx`

- `MobileReviewSettingsDrawer`

### `web/src/components/overlay/MobileTimelineDrawer.tsx`

- `MobileTimelineDrawer`

### `web/src/components/overlay/MultiExportDialog.tsx`

- `MultiExportDialog`

### `web/src/components/overlay/ObjectTrackOverlay.tsx`

- `ObjectTrackOverlay`
- `generateColorFromId`

### `web/src/components/overlay/PtzControlPanel.tsx`

- `PtzControlPanel`

### `web/src/components/overlay/ReviewActivityCalendar.tsx`

- `formatCalendarDay`
- `getTodayInTimezone`
- `ReviewActivityCalendar`
- `ReviewActivityDay`
- `TimezoneAwareCalendar`

### `web/src/components/overlay/RoleChangeDialog.tsx`

- `RoleChangeDialog`

### `web/src/components/overlay/SaveExportOverlay.tsx`

- `SaveExportOverlay`

### `web/src/components/overlay/SetPasswordDialog.tsx`

- `SetPasswordDialog`

### `web/src/components/overlay/ShareTimestampDialog.tsx`

- `ShareTimestampDialog`
- `ShareTimestampContent`
- `CustomTimestampSelector`

### `web/src/components/overlay/chip/GenAISummaryChip.tsx`

- `GenAISummaryChip`
- `GenAISummaryDialog`

### `web/src/components/overlay/detail/AnnotationOffsetSlider.tsx`

- `AnnotationOffsetSlider`

### `web/src/components/overlay/detail/AnnotationSettingsPane.tsx`

- `AnnotationSettingsPane`

### `web/src/components/overlay/detail/DetailActionsMenu.tsx`

- `DetailActionsMenu`

### `web/src/components/overlay/detail/FaceCreateWizardDialog.tsx`

- `CreateFaceWizardDialog`

### `web/src/components/overlay/detail/ObjectPath.tsx`

- `ObjectPath`

### `web/src/components/overlay/detail/ObjectPathPlotter.tsx`

- `ObjectPathPlotter`
- `getTimeRangeInSeconds`

### `web/src/components/overlay/detail/SaveAllPreviewPopover.tsx`

- `SaveAllPreviewPopover`

### `web/src/components/overlay/detail/SearchDetailDialog.tsx`

- `TabsWithActions`
- `AnnotationSettings`
- `DialogContentComponent`
- `SearchDetailDialog`
- `ObjectDetailsTab`
- `ObjectSnapshotTab`
- `VideoTab`

### `web/src/components/overlay/detail/TrackingDetails.tsx`

- `TrackingDetails`
- `LifecycleIconRow`

### `web/src/components/overlay/dialog/AttributeSelectDialog.tsx`

- `AttributeSelectDialog`

### `web/src/components/overlay/dialog/CustomSuspensionDialog.tsx`

- `pad`
- `isValidDate`
- `wallClockShiftMs`
- `toWallClock`
- `fromWallClock`
- `CustomSuspensionDialog`

### `web/src/components/overlay/dialog/DeleteCameraDialog.tsx`

- `DeleteCameraDialog`

### `web/src/components/overlay/dialog/FrigatePlusDialog.tsx`

- `FrigatePlusDialog`

### `web/src/components/overlay/dialog/ImportUiSettingsDialog.tsx`

- `ImportUiSettingsDialog`

### `web/src/components/overlay/dialog/MultiSelectDialog.tsx`

- `MultiSelectDialog`

### `web/src/components/overlay/dialog/OptionAndInputDialog.tsx`

- `OptionAndInputDialog`

### `web/src/components/overlay/dialog/PlatformAwareDialog.tsx`

- `PlatformAwareDialog`
- `PlatformAwareSheet`

### `web/src/components/overlay/dialog/RestartDialog.tsx`

- `RestartDialog`

### `web/src/components/overlay/dialog/SearchFilterDialog.tsx`

- `SearchFilterDialog`
- `TimeRangeFilterContent`
- `ZoneFilterContent`
- `SubFilterContent`
- `ScoreFilterContent`
- `SpeedFilterContent`
- `SnapshotClipFilterContent`
- `RecognizedLicensePlatesFilterContent`
- `AttributeFilterContent`

### `web/src/components/overlay/dialog/TextEntryDialog.tsx`

- `TextEntryDialog`

### `web/src/components/overlay/dialog/TrainFilterDialog.tsx`

- `TrainFilterDialog`
- `ClassFilterContent`
- `ScoreFilterContent`

### `web/src/components/overlay/dialog/UploadImageDialog.tsx`

- `UploadImageDialog`

### `web/src/components/player/BirdseyeLivePlayer.tsx`

- `BirdseyeLivePlayer`

### `web/src/components/player/GenericVideoPlayer.tsx`

- `GenericVideoPlayer`

### `web/src/components/player/HlsVideoPlayer.tsx`

- `HlsVideoPlayer`

### `web/src/components/player/JSMpegPlayer.tsx`

- `JSMpegPlayer`

### `web/src/components/player/LivePlayer.tsx`

- `LivePlayer`
- `captureVideoFrame`

### `web/src/components/player/LiveStreamGovernor.ts`

- `total`

### `web/src/components/player/LiveStreamSelect.tsx`

- `LiveStreamSelect`

### `web/src/components/player/MsePlayer.tsx`

- `MSEPlayer`

### `web/src/components/player/PlayerStats.tsx`

- `PlayerStats`

### `web/src/components/player/PreviewPlayer.tsx`

- `PreviewPlayer`
- `PreviewVideoPlayer`
- `PreviewFramesPlayer`

### `web/src/components/player/PreviewThumbnailPlayer.tsx`

- `PreviewThumbnailPlayer`
- `PreviewContent`

### `web/src/components/player/QualitySelector.tsx`

- `useQualitySubtitles`
- `QualitySelector`
- `QualitySelectorContent`

### `web/src/components/player/StreamTechnologySelect.tsx`

- `StreamTechnologySelect`

### `web/src/components/player/VideoControls.tsx`

- `VideoControls`
- `FrigatePlusUploadButton`

### `web/src/components/player/WebRTCPlayer.tsx`

- `WebRtcPlayer`

### `web/src/components/player/dynamic/DynamicVideoPlayer.tsx`

- `DynamicVideoPlayer`

### `web/src/components/preview/ScrubbablePreview.tsx`

- `VideoPreview`
- `InProgressPreview`

### `web/src/components/settings/CameraStreamingDialog.tsx`

- `CameraStreamingDialog`

### `web/src/components/settings/CameraWizardDialog.tsx`

- `wizardReducer`
- `CameraWizardDialog`

### `web/src/components/settings/CloneCameraDialog.tsx`

- `CloneCameraDialog`

### `web/src/components/settings/MotionMaskEditPane.tsx`

- `MotionMaskEditPane`

### `web/src/components/settings/ObjectMaskEditPane.tsx`

- `ObjectMaskEditPane`
- `ZoneObjectSelector`

### `web/src/components/settings/PolygonCanvas.tsx`

- `PolygonCanvas`

### `web/src/components/settings/PolygonDrawer.tsx`

- `PolygonDrawer`

### `web/src/components/settings/PolygonEditControls.tsx`

- `PolygonEditControls`

### `web/src/components/settings/PolygonItem.tsx`

- `PolygonItem`

### `web/src/components/settings/ProfileSectionDropdown.tsx`

- `ProfileSectionDropdown`

### `web/src/components/settings/SearchSettings.tsx`

- `ExploreSettings`
- `SearchTypeContent`

### `web/src/components/settings/ZoneEditPane.tsx`

- `ZoneEditPane`
- `ZoneObjectSelector`

### `web/src/components/settings/wizard/OnvifProbeResults.tsx`

- `OnvifProbeResults`
- `CandidateItem`

### `web/src/components/settings/wizard/Step1NameCamera.tsx`

- `Step1NameCamera`

### `web/src/components/settings/wizard/Step2ProbeOrSnapshot.tsx`

- `Step2ProbeOrSnapshot`
- `StreamDetails`
- `ProbeFooterButtons`

### `web/src/components/settings/wizard/Step3StreamConfig.tsx`

- `Step3StreamConfig`

### `web/src/components/settings/wizard/Step4Validation.tsx`

- `Step4Validation`
- `StreamIssues`
- `BandwidthDisplay`
- `StreamPreview`

### `web/src/components/setup/SetupAccount.tsx`

- `SetupAccount`

### `web/src/components/setup/SetupCamera.tsx`

- `SetupCamera`

### `web/src/components/setup/SetupComplete.tsx`

- `SetupComplete`

### `web/src/components/setup/SetupDetector.tsx`

- `SetupDetector`

### `web/src/components/setup/SetupHwAccel.tsx`

- `normalizeCodec`
- `SetupHwAccel`

### `web/src/components/setup/SetupRecording.tsx`

- `SetupRecording`

### `web/src/components/setup/SetupWelcome.tsx`

- `SetupWelcome`

### `web/src/components/timeline/DetailStream.tsx`

- `DetailStream`
- `ReviewGroup`
- `EventList`
- `LifecycleItem`
- `ObjectTimeline`

### `web/src/components/timeline/EventMenu.tsx`

- `EventMenu`

### `web/src/components/timeline/EventReviewTimeline.tsx`

- `EventReviewTimeline`

### `web/src/components/timeline/EventSegment.tsx`

- `EventSegment`

### `web/src/components/timeline/MotionReviewTimeline.tsx`

- `MotionReviewTimeline`

### `web/src/components/timeline/MotionSegment.tsx`

- `MotionSegment`

### `web/src/components/timeline/ReviewTimeline.tsx`

- `ReviewTimeline`

### `web/src/components/timeline/SummarySegment.tsx`

- `SummarySegment`

### `web/src/components/timeline/SummaryTimeline.tsx`

- `SummaryTimeline`

### `web/src/components/timeline/segment-metadata.tsx`

- `MinimapBounds`
- `Tick`
- `Timestamp`

### `web/src/components/trigger/TriggerWizardDialog.tsx`

- `wizardReducer`
- `TriggerWizardDialog`

### `web/src/components/trigger/wizard/Step1NameAndType.tsx`

- `Step1NameAndType`

### `web/src/components/trigger/wizard/Step2ConfigureData.tsx`

- `Step2ConfigureData`

### `web/src/components/trigger/wizard/Step3ThresholdAndActions.tsx`

- `Step3ThresholdAndActions`

### `web/src/components/ui/badge.tsx`

- `Badge`

### `web/src/components/ui/calendar-range.tsx`

- `getDateAdjustedForTimezone`
- `DateRangePicker`: The DateRangePicker component allows a user to select a range of dates

### `web/src/components/ui/calendar.tsx`

- `Calendar`

### `web/src/components/ui/circular-progress-bar.tsx`

- `AnimatedCircularProgressBar`

### `web/src/components/ui/form.tsx`

- `useFormField`

### `web/src/components/ui/pagination.tsx`

- `Pagination`

### `web/src/components/ui/sidebar.tsx`

- `useSidebar`

### `web/src/components/ui/skeleton.tsx`

- `Skeleton`

### `web/src/components/ui/sonner.tsx`

- `Toaster`

### `web/src/components/ws/WsMessageFeed.tsx`

- `matchesCategories`
- `WsMessageFeed`
- `TopicFilterButton`
- `TopicFilterContent`
- `WsCamerasFilterButton`
- `WsCamerasFilterContent`

### `web/src/components/ws/WsMessageRow.tsx`

- `getEventTypeColor`
- `getTrackedObjectTypeColor`
- `getTopicCategory`
- `formatTimestamp`
- `getPayloadSummary`
- `getTrackedObjectUpdateSummary`
- `extractTypeForBadge`
- `shouldShowTypeBadge`
- `shouldShowSummary`
- `escapeHtml`
- `highlightJson`
- `CopyJsonButton`
- `WsMessageRow`

### `web/src/context/auth-provider.tsx`

- `AuthProvider`

### `web/src/context/detail-stream-context.tsx`

- `DetailStreamProvider`
- `useDetailStream`

### `web/src/context/language-provider.tsx`

- `LanguageProvider`
- `useLanguage`

### `web/src/context/providers.tsx`

- `providers`

### `web/src/context/statusbar-provider.tsx`

- `StatusBarMessagesProvider`

### `web/src/context/streaming-settings-provider.tsx`

- `StreamingSettingsProvider`
- `useStreamingSettings`

### `web/src/context/theme-provider.tsx`

- `friendlyColorSchemeName`
- `updateThemeMetaTags`
- `ThemeProvider`
- `useTheme`

### `web/src/hooks/resize-observer.ts`

- `useResizeObserver`

### `web/src/hooks/use-allowed-cameras.ts`

- `useAllowedCameras`

### `web/src/hooks/use-api-filter.ts`

- `getStringifiedArgs`
- `useApiFilter`
- `useApiFilterArgs`

### `web/src/hooks/use-auto-live-stream.ts`

- `governorFor`
- `useAutoLiveStream`

### `web/src/hooks/use-camera-activity.ts`

- `isCameraOffline`
- `useCameraActivity`
- `useCameraMotionNextTimestamp`
- `useCameraMotionOnlyRanges`

### `web/src/hooks/use-camera-friendly-name.ts`

- `resolveCameraName`
- `useCameraFriendlyName`

### `web/src/hooks/use-camera-live-mode.ts`

- `resolveLiveMode`
- `useCameraLiveMode`

### `web/src/hooks/use-camera-previews.ts`

- `useCameraPreviews`
- `getPreviewForTimeRange`
- `usePreviewForTimeRange`

### `web/src/hooks/use-config-messages.ts`

- `useConfigMessages`

### `web/src/hooks/use-config-override.ts`

- `stripInternalFields`
- `normalizeConfigValue`
- `stripHiddenPaths`: Remove hidden-field paths from a value before comparison so fields...
- `stripAutoDerivedMissingFromGlobal`: Drop auto-derived field paths from the camera value when...
- `getDefaultFilter`: Resolve the schema defaults for a single `<section>.filters` entry,...
- `withDefaultFilters`: Complete a global baseline with the filter entries the backend only...
- `isAutoDerivedMissingFromGlobal`: Whether the given field is auto-derived for `sectionPath`...
- `collapseEmpty`: Collapse null and empty-object values for override comparisons so...
- `pickFields`
- `useConfigOverride`: Hook to detect config overrides between global and camera level
- `useAllCameraOverrides`: Hook to get all overridden fields for a camera
- `collectFieldDeltas`: Collect leaf-level field differences between a global section value...
- `collectDefinedLeafPaths`: Walk a partial config object and return the dot-paths of every leaf...
- `isPathAllowed`
- `getEffectiveGlobalBaseline`: Resolve the effective global baseline used for override comparisons
- `deriveSyntheticGlobalValue`
- `isCrossCameraIgnoredPath`: Paths that are intentionally hidden from the cross-camera override...
- `useCamerasOverridingSection`: Hook to find every camera that overrides a given global section
- `useCameraSectionDeltas`: Hook returning the field-level deltas between a single camera's base...
- `useProfileSectionDeltas`: Hook returning the field-level deltas between a single profile's...

### `web/src/hooks/use-config-schema.ts`

- `getSchemaDefinitions`
- `extractSectionSchema`: Extracts and resolves a section schema from the full config schema...
- `useSectionSchema`: Hook to get a resolved section schema Efficiently caches resolved...
- `useConfigSchema`: Hook to get the raw config schema

### `web/src/hooks/use-contextmenu.ts`

- `useContextMenu`

### `web/src/hooks/use-date-locale.ts`

- `useDateLocale`

### `web/src/hooks/use-date-utils.ts`

- `useFormattedTimestamp`
- `useFormattedRange`
- `useTimezone`
- `use24HourTime`
- `useTimeFormat`: Returns the resolved time format key ("24hour" / "12hour") based on...
- `useFormattedHour`

### `web/src/hooks/use-deep-memo.ts`

- `useDeepMemo`

### `web/src/hooks/use-deferred-stream-metadata.ts`

- `useDeferredStreamMetadata`: Hook that fetches go2rtc stream metadata with deferred loading

### `web/src/hooks/use-doc-domain.ts`

- `useDocDomain`: Hook to get documentation URLs based on current language

### `web/src/hooks/use-draggable-element.ts`

- `useDraggableElement`

### `web/src/hooks/use-event-segment-utils.ts`

- `useEventSegmentUtils`

### `web/src/hooks/use-fullscreen.ts`

- `getFullscreenElement`
- `exitFullscreen`
- `enterFullScreen`
- `addEventListeners`
- `removeEventListeners`
- `useFullscreen`

### `web/src/hooks/use-global-mutate.ts`

- `useGlobalMutation`

### `web/src/hooks/use-hardware-health.ts`

- `useHardwareHealth`

### `web/src/hooks/use-has-full-camera-access.ts`

- `useHasFullCameraAccess`: Returns true if the current user has access to all cameras

### `web/src/hooks/use-health-checks.ts`

- `subscribe`
- `getState`
- `update`
- `probeCamera`
- `runStreamChecks`
- `useHealthChecks`

### `web/src/hooks/use-health-problems.ts`

- `useHealthProblems`: Every row of the Health tab's Notices list: registry notices plus...

### `web/src/hooks/use-history-back.ts`

- `useHistoryBack`: Hook that manages browser history for overlay components (dialogs,...

### `web/src/hooks/use-hour-rollover.ts`

- `useHourRollover`: Runs `callback` several times past each hour boundary; must be...

### `web/src/hooks/use-is-admin.ts`

- `useIsAdmin`

### `web/src/hooks/use-is-custom-role.ts`

- `useIsCustomRole`

### `web/src/hooks/use-keyboard-listener.tsx`

- `handledElsewhere`
- `useKeyboardListener`

### `web/src/hooks/use-motion-segment-utils.ts`

- `useMotionSegmentUtils`

### `web/src/hooks/use-mouse-listener.ts`

- `useScrollLockout`

### `web/src/hooks/use-navigation.ts`

- `useNavigation`

### `web/src/hooks/use-notices.ts`

- `hiddenAt`: When a hidden notice was acknowledged or muted
- `useNotices`: Active notices come from a REST snapshot, then from every `notices`...

### `web/src/hooks/use-optimistic-state.ts`

- `useOptimisticState`

### `web/src/hooks/use-overlay-state.tsx`

- `useOverlayState`
- `usePersistedOverlayState`
- `useUserPersistedOverlayState`: Like usePersistedOverlayState, but namespaces the persistence...
- `useHashState`
- `useSearchEffect`

### `web/src/hooks/use-persistence.ts`

- `usePersistence`

### `web/src/hooks/use-plus-rate-limit.ts`

- `getPlusRetryAfter`: The wait Frigate+ asked for when a request failed because of its...
- `formatPlusWait`: A wait in seconds as a readable duration, such as "1 day, 1 hour"
- `usePlusRateLimit`: Messages telling the user Frigate+ is rate limiting requests

### `web/src/hooks/use-polygon-states.ts`

- `usePolygonStates`: Hook to get enabled state for a polygon from websocket state

### `web/src/hooks/use-press.ts`

- `usePress`

### `web/src/hooks/use-review-descriptions.ts`

- `useReviewDescriptions`: Gating and dispatch for re-running a review item through GenAI...

### `web/src/hooks/use-session-persistence.ts`

- `useSessionPersistence`

### `web/src/hooks/use-stats.ts`

- `problem`
- `useStats`
- `useAutoFrigateStats`

### `web/src/hooks/use-status-messages.ts`

- `useStatusMessages`: Publishes the stats problems and reindex progress to the status bar,...

### `web/src/hooks/use-suggestions.ts`

- `useSuggestions`

### `web/src/hooks/use-tap-utils.ts`

- `useTapUtils`

### `web/src/hooks/use-timeline-utils.ts`

- `useTimelineUtils`

### `web/src/hooks/use-timeline-zoom.ts`

- `useTimelineZoom`

### `web/src/hooks/use-user-interaction.ts`

- `useUserInteraction`

### `web/src/hooks/use-user-persistence.ts`

- `getUserNamespacedKey`: Compute the user-namespaced key for a given base key and username
- `deleteUserNamespacedKey`: Delete a user-namespaced key from storage
- `getMigratedKeys`: Get the set of keys that have already been migrated for a specific user
- `markKeyAsMigrated`: Mark a key as migrated for a specific user
- `useUserPersistence`: Hook for user-namespaced persistence with automatic migration from...

### `web/src/hooks/use-video-dimensions.ts`

- `useVideoDimensions`

### `web/src/hooks/use-webrtc-availability.ts`

- `evaluateStreamWebRTCAvailability`: Split out of the hook so the decision can be exercised...
- `describeGlobalReason`: Console detail for a reason decided by the global availability check
- `useWebRTCGloballyAvailable`: Browser support, go2rtc config, and a live handshake probe...
- `useWebRTCAvailableForStream`: Per-stream WebRTC availability for selectors and auto-selection

### `web/src/hooks/use-ws-message-buffer.ts`

- `useWsMessageBuffer`

### `web/src/hooks/use-zone-friendly-name.ts`

- `resolveZoneName`
- `useZoneFriendlyName`

### `web/src/lib/config-schema/errorMessages.ts`

- `createErrorTransformer`: Creates an error transformer function for RJSF Transforms technical...
- `extractFieldPath`: Extracts field path from a Pydantic validation error location
- `transformPydanticErrors`: Transforms Pydantic validation errors into RJSF-compatible errors

### `web/src/lib/config-schema/transformer.ts`

- `isSchemaObject`
- `schemaHasType`
- `normalizeNullableSchema`: Normalizes nullable schemas by unwrapping anyOf/oneOf [Type, null]...
- `resolveSchemaRefs`: Resolves $ref references in a JSON Schema This converts Pydantic's...
- `resolveAndCleanSchema`: Wrapper that resolves refs and strips $defs from result Use this as...
- `getWidgetForField`: Determines the appropriate widget for a schema field
- `generateUiSchema`: Generates a uiSchema for a given JSON Schema
- `stripHiddenFieldsFromSchema`: Removes hidden field properties from the JSON schema itself so...
- `removePropertyBySegments`
- `transformSchema`: Transforms a Pydantic JSON Schema to RJSF format Resolves references...
- `extractSchemaSection`: Extracts a subsection of the schema by path Useful for rendering...
- `applySchemaDefaults`: Merges default values from schema into form data

### `web/src/lib/formatTimeAgo.ts`

- `formatTimeAgo`

### `web/src/lib/utils.ts`

- `cn`
- `mergeUiSchema`: Deep merges uiSchema objects, preserving nested properties from the...
- `isJsonObject`: Type guard to check if a value is a JsonObject (non-array object)

### `web/src/pages/AccessDenied.tsx`

- `AccessDenied`

### `web/src/pages/Chat.tsx`

- `hasText`
- `toWire`
- `ChatPage`

### `web/src/pages/ClassificationModel.tsx`

- `ClassificationModelPage`

### `web/src/pages/ConfigEditor.tsx`

- `ConfigEditor`

### `web/src/pages/Events.tsx`

- `Events`
- `getHoursAgo`

### `web/src/pages/Explore.tsx`

- `Explore`

### `web/src/pages/Exports.tsx`

- `Exports`
- `AllExportsView`
- `CaseView`
- `CaseEditorDialog`
- `CaseAddExportDialog`
- `CaseAssignmentDialog`

### `web/src/pages/FaceLibrary.tsx`

- `FaceLibrary`
- `LibrarySelector`
- `TrainingGrid`
- `FaceAttemptGroup`
- `FaceGrid`

### `web/src/pages/Live.tsx`

- `Live`

### `web/src/pages/LoginPage.tsx`

- `LoginPage`

### `web/src/pages/Logs.tsx`

- `Logs`
- `LogLineData`

### `web/src/pages/MotionSearch.tsx`

- `MotionSearch`

### `web/src/pages/NoMatch.tsx`

- `NoMatch`

### `web/src/pages/Replay.tsx`

- `Replay`
- `ObjectList`

### `web/src/pages/Settings.tsx`

- `parsePendingDataKey`
- `createSectionPage`
- `getCurrentComponent`
- `MobileMenuItem`
- `Settings`
- `CameraSelectButton`

### `web/src/pages/SetupWizard.tsx`

- `wizardReducer`
- `SetupWizard`

### `web/src/pages/System.tsx`

- `System`

### `web/src/pages/UIPlayground.tsx`

- `ColorSwatch`
- `generateRandomMotionAudioData`
- `generateRandomEvent`
- `UIPlayground`

### `web/src/types/cameraWizard.ts`

- `inferCameraBrand`: Best-effort brand from a camera URL, so the wizard's brand-specific...

### `web/src/utils/browserUtil.ts`

- `shareOrCopy`

### `web/src/utils/cameraClone.ts`

- `resolveDef`
- `stripAutoDefaultFilters`: Reduce each filter entry to the fields that differ from the...
- `stripDictEntryFields`: Strip runtime-only fields from each entry of a dict-of-objects (mask...
- `extractFilterMasks`: Per-object masks (`objects.filters.<label>.mask`) for the labels...
- `stripResetMarkers`: Drop `""` (Reset) markers : meaningless for a new camera and unsafe...
- `bundleNewCameraPayload`: Collapse per-section payloads into one camera-level `…/add` payload
- `cleanupFfmpegInputArgs`: Drop empty `*_args` arrays from ffmpeg inputs : the establishing...
- `restoreFfmpegPaths`: Replace each ffmpeg input's `path` with the unmasked value from...
- `applyDetectComputedDefaults`: Replay the backend's per-camera detect-field formulas on the...
- `resolutionsMatch`: Exact-match detect dimensions
- `getCategoryDefaults`: Initial selection set
- `buildClonedCameraPayloads`: Build the ordered payloads to PUT
- `buildClonePreviewItems`: Flatten payloads to `SaveAllPreviewItem`s with camera-relative...

### `web/src/utils/cameraUtil.ts`

- `processCameraName`: Processes a user-entered camera name and returns both the final...
- `detectReolinkCamera`: Detect Reolink camera capabilities and recommend optimal protocol...
- `maskUri`: Mask credentials in RTSP URIs for display
- `calculateDetectDimensions`
- `detectCameraAudioFeatures`
- `codecsFromMedia`
- `mediaDirection`
- `codecsForKind`
- `getStreamVideoCodecs`
- `getPlaybackAudioCodecs`
- `isReplayCamera`: Check if a camera name is a debug replay camera
- `isHevcCodec`
- `isRecordingStream`
- `hevcRecordingStreamId`: First recording stream probed as H.265

### `web/src/utils/canvasUtil.ts`

- `getAveragePoint`
- `getDistance`
- `dragBoundFunc`
- `minMax`
- `interpolatePoints`
- `parseCoordinates`
- `flattenPoints`
- `toRGBColorString`
- `masksAreIdentical`
- `snapPointToLines`
- `snapPointToLine`

### `web/src/utils/chatUtil.ts`

- `streamChatCompletion`
- `toolResponsesById`: Map each tool result message to its tool_call_id for response lookup
- `toolCallsForMessage`: Derive the display tool calls for one assistant message
- `formatToolName`: Human-readable tool name: "search_objects" -> "Search Objects"
- `hasStringId`
- `getEventIdsFromToolCalls`: Collect event ids from tool responses that reference tracked...
- `parseAttachedEvent`
- `prependAttachment`
- `getFindSimilarObjectsFromToolCalls`: Parse find_similar_objects tool call response(s) into...

### `web/src/utils/codecSupport.ts`

- `canPlayMimeType`
- `isCodecFamilySupported`: Fails open: unknown codecs and NULL (legacy) codecs report...

### `web/src/utils/colorUtil.ts`

- `generateColors`
- `adjustColorBrightness`

### `web/src/utils/configHealth.ts`

- `healthMessages`
- `isActive`
- `toProblem`
- `inheritsGlobal`: Whether a camera section still carries the global section's values
- `evaluateConfigHealth`

### `web/src/utils/configUtil.ts`

- `stripRedactedCredentials`: Recursively strip any key whose value is the redaction sentinel...
- `getBaseCameraSectionValue`: Get the saved-config value for a camera section, which is what the...
- `replaceArraysCustomizer`
- `mergeProfileOverrides`
- `parseProfileFromSectionPath`: Parse a section path that may encode a profile reference
- `buildOverrides`
- `changedOrderedMapPaths`
- `applyOrderedMaps`
- `flattenOverrides`
- `unsetWithWildcard`
- `sanitizeSectionData`
- `buildConfigDataForPath`
- `hasMatchAtPath`
- `requiresRestartForOverrides`
- `requiresRestartForFieldPath`
- `getSchemaDefinitions`
- `extractSectionSchema`
- `prepareSectionSavePayload`
- `mergeSectionConfig`
- `getSectionConfig`
- `getEffectiveAttributeLabels`: Resolve the effective attribute label set at a given scope
- `buildHiddenFieldContext`: Build a `HiddenFieldContext` for the common case where a callsite...
- `getEffectiveHiddenFields`: Resolve the effective hidden-field patterns for a section
- `resolveHiddenFieldEntries`
- `pathMatchesHiddenPattern`: Match a delta path against a hidden-field pattern

### `web/src/utils/credentialMask.ts`

- `isMaskedPath`
- `maskCredentials`
- `hasCredentials`

### `web/src/utils/dateUtil.ts`

- `longToDate`
- `epochToLong`
- `dateToLong`
- `getDateTimeYesterday`
- `getNowYesterday`
- `getNowYesterdayInLong`
- `getResolvedTimeZone`: Attempts to get the system's time zone using Intl.DateTimeFormat
- `formatUnixTimestampToDateTime`: Formats a Unix timestamp into a human-readable date/time string
- `getDurationFromTimestamps`: This function takes in start and end time in unix timestamp, and...
- `formatSecondsToDuration`
- `getUTCOffset`: Adapted from https://stackoverflow.com/a/29268535 this takes a...
- `getRangeForTimestamp`
- `endOfHourOrCurrentTime`
- `getBeginningOfDayTimestamp`
- `getEndOfDayTimestamp`
- `isCurrentHour`
- `isCurrentOrPreviousHour`
- `convertLocalDateToTimestamp`
- `getIntlDateFormat`
- `formatDateToLocaleString`
- `to24Hour`
- `isValidTimeRange`
- `convertTo12Hour`

### `web/src/utils/detectionHardware.ts`

- `recommendedDetectorCount`: How many detectors to suggest for a model serving this many cameras
- `hardwareForDevices`: The hardware whose units cover every one of these device strings
- `resolveUnitDevice`: The unit device string a configured device refers to
- `summarizeDevices`: A short summary of the hardware a model runs on

### `web/src/utils/exportUtil.ts`

- `isCaseDownloadReady`

### `web/src/utils/go2rtcFfmpeg.ts`

- `isRecognizedFragment`
- `parseFfmpegUrl`
- `parseFfmpegBaseAndExtras`
- `buildFfmpegUrl`
- `toggleFfmpegMode`

### `web/src/utils/health.ts`

- `runnerNames`: Detector runner names exactly as the backend's runner_names() builds...
- `devicePresence`: Whether a configured device string was found by the hardware probe
- `detectionRows`
- `hwaccelFamily`
- `decoderUsage`
- `valueKey`
- `hwaccelRows`
- `acceleratorKeysFor`: Probe keys that satisfy a requested device string
- `acceleratorPresent`
- `inferenceIsSlow`: Whether an enrichment's inference is past the warning line its chart...
- `enrichmentSpecs`
- `enrichmentRows`
- `cameraConnectionCells`: enabled, non-replay cameras whose latest connection is not excellent
- `activeCameras`
- `isStartupWindow`

### `web/src/utils/healthSort.ts`

- `sortHealthProblems`: errors first, then warnings, then info; within a severity by source,...

### `web/src/utils/heicUtil.ts`

- `isHeicFile`: Check whether a file is HEIC/HEIF
- `convertHeicToJpeg`: Convert a HEIC/HEIF file to a JPEG file

### `web/src/utils/i18n.ts`

- `getTranslatedLabel`

### `web/src/utils/iconUtil.tsx`

- `getAttributeLabels`
- `isValidIconName`
- `getIconForLabel`
- `getVerifiedIcon`
- `getRecognizedPlateIcon`

### `web/src/utils/isIFrame.ts`

- `isInIframe`

### `web/src/utils/lifecycleUtil.ts`

- `getLifecycleItemDescription`

### `web/src/utils/liveTranscode.ts`

- `defaultTranscodeBitrate`
- `transcodeStreamName`
- `isTranscodeStreamName`
- `transcodeBitrateFor`: A generated stream's configured bitrate, or undefined for other streams
- `reconcileTranscodeStreams`: Drop transcoded entries that are no longer generated and append...
- `isRestreamedStream`: Whether go2rtc serves a live stream

### `web/src/utils/logUtil.ts`

- `parseLogLines`

### `web/src/utils/modelUtil.ts`

- `getSceneLabel`: Display name for a scene; custom scenes are shown as the user named them
- `getSceneChoices`: The scenes a detect section can choose from: those of the configured...
- `getModelForCamera`: The model a camera runs on, matched by the camera's detect scene
- `getPrimaryModel`: The model used when the question is not about a specific camera
- `getAllAttributes`: Every object attribute across all configured models
- `isAttributeLabel`: Whether a label is an attribute of any configured model
- `isAttributeOfLabel`: Whether an attribute belongs to a parent label in any configured model

### `web/src/utils/passwordUtil.ts`

- `getPasswordRequirements`

### `web/src/utils/plusModels.ts`

- `describeSupportedDetectors`: The detectors to show for a model

### `web/src/utils/profileColors.ts`

- `getProfileColor`: Get a deterministic color for a profile name

### `web/src/utils/recordingReviewUrl.ts`

- `parseRecordingReviewLink`
- `createRecordingReviewUrl`

### `web/src/utils/runtimeOverrides.ts`

- `getConfiguredFieldValue`: The value a field holds in yaml, or undefined when the backend...
- `getRuntimeOverride`: Describes a field whose live value has drifted from the saved...
- `isSectionRuntimeDisabled`: Whether a section is enabled in yaml but turned off on the running...
- `applyConfiguredToggles`: Overlays the saved config values onto a section so the form edits...
- `resolveMessageKey`: Picks the wording for a message

### `web/src/utils/setupWizard.ts`

- `isSetupDismissed`
- `dismissSetup`

### `web/src/utils/snapshotUtil.ts`

- `fetchCameraSnapshot`
- `blobToDataUrl`
- `downloadSnapshot`
- `generateSnapshotFilename`
- `grabVideoSnapshot`

### `web/src/utils/storageUtil.ts`

- `getUnitSize`
- `getUnitSizeFromBytes`

### `web/src/utils/streamHealth.ts`

- `recordCopiesAudio`: Whether the record output keeps the camera's audio codec
- `streamHealth`: Turn one stream check run into notice rows plus the counts a summary...

### `web/src/utils/streamIssues.ts`

- `errorText`
- `lastErrorLine`: The human-readable end of an ffprobe error; the first lines are plumbing
- `ffprobeToTestResult`: Parse one entry of the ffprobe API response the way the wizard does
- `getStreamIssues`: The wizard's Stream Validation rules, unchanged, over plain input
- `resolveRestreamSource`: For an input that points at a go2rtc restream, find the camera URL...

### `web/src/utils/stringUtil.ts`

- `capitalizeFirstLetter`
- `capitalizeAll`
- `generateFixedHash`: Generates a fixed-length hash from a camera name for use as a valid...
- `isValidId`: Checks if a string is a valid camera name identifier
- `formatList`: Formats a list of strings into a human-readable format with proper...

### `web/src/utils/timelineUtil.tsx`

- `getChunkedTimeDay`
- `findChunkIndex`: Find the chunk index that contains the given timestamp
- `getChunkedTimeRange`

### `web/src/utils/uiSettingsTransfer.ts`

- `layoutKeyForGroup`
- `storageKey`
- `readTransferable`
- `buildExportPayload`
- `exportFileName`
- `downloadJson`
- `parseUiSettingsFile`
- `validPreferenceEntries`
- `summarizeImport`
- `layoutIsNatural`
- `importedLayoutsNaturalAspect`
- `hasImportableContent`
- `applyImportPayload`

### `web/src/utils/videoUtil.ts`

- `calculateInpointOffset`: the HLS endpoint returns the vod segments with the first segment of...
- `calculateSeekPosition`: Calculates the video player time (in seconds) for a given timestamp...
- `playWithTemporaryMuteFallback`: Attempts to play the video, and if it fails due to a...

### `web/src/utils/webrtcProbe.ts`

- `describeError`
- `runProbe`
- `runProbes`
- `probeWebRTCAvailability`: Probes the streams in order, moving on only when go2rtc refuses one
- `resetWebRTCProbe`: Clears the cached probe result (e.g

### `web/src/utils/webrtcUtil.ts`

- `webRTCIceServers`: ICE servers for browser peer connections, falling back to public STUN
- `browserSupportsWebRTC`
- `normalizeCodec`
- `browserWebRTCVideoCodecs`: The set of video codec names the browser can receive over WebRTC
- `browserSupportsWebRTCVideoCodec`
- `logWebRTCUnavailable`: Logs why WebRTC is unavailable, supplementing the short message...
- `resetWebRTCUnavailableLog`: Clears the emitted messages (e.g

### `web/src/utils/wsUtil.ts`

- `extractCameraName`

### `web/src/utils/zoneEdutUtil.ts`

- `zoneReferenceUpdates`: Build the camera-level config_data that follows a zone rename or delete

### `web/src/views/button/TooltipButton.tsx`

- `TooltipButton`

### `web/src/views/classification/ModelSelectionView.tsx`

- `ModelSelectionView`
- `NoModelsView`
- `ModelCard`

### `web/src/views/classification/ModelTrainingView.tsx`

- `ModelTrainingView`
- `LibrarySelector`
- `DatasetGrid`
- `matchesTrainClass`
- `TrainGrid`
- `StateTrainGrid`
- `ObjectTrainGrid`

### `web/src/views/events/EventView.tsx`

- `EventView`
- `DetectionReview`
- `MotionReview`

### `web/src/views/events/MotionPreviewsPane.tsx`

- `getCropRegionForCells`
- `getContainedMediaRect`
- `getPreviewForMotionRange`
- `getRangeOverlapSeconds`
- `getMotionHeatmapForRange`
- `MotionPreviewClip`
- `MotionPreviewsPane`

### `web/src/views/explore/ExploreView.tsx`

- `ExploreView`
- `ThumbnailRow`
- `ExploreThumbnailImage`

### `web/src/views/live/DraggableGridLayout.tsx`

- `DraggableGridLayout`

### `web/src/views/live/LiveBirdseyeView.tsx`

- `LiveBirdseyeView`

### `web/src/views/live/LiveCameraView.tsx`

- `LiveCameraView`
- `FrigateCameraFeatures`

### `web/src/views/live/LiveDashboardView.tsx`

- `LiveDashboardView`
- `NoCameraView`

### `web/src/views/motion-search/MotionSearchDialog.tsx`

- `MotionSearchDialog`
- `SearchRangeSelector`

### `web/src/views/motion-search/MotionSearchROICanvas.tsx`

- `MotionSearchROICanvas`

### `web/src/views/motion-search/MotionSearchView.tsx`

- `MotionSearchView`
- `SearchResultItem`

### `web/src/views/recording/RecordingView.tsx`

- `RecordingView`
- `Timeline`

### `web/src/views/search/SearchView.tsx`

- `SearchView`

### `web/src/views/settings/AuthenticationView.tsx`

- `AuthenticationView`

### `web/src/views/settings/CameraManagementView.tsx`

- `CameraManagementView`
- `ReorderSaveStatusIndicator`
- `ActiveCameraRow`
- `DisabledCameraRow`
- `CameraStatusSelect`
- `CameraDetailsEditor`
- `CameraTypeSection`
- `ProfileCameraEnableSection`

### `web/src/views/settings/EnrichmentsSettingsView.tsx`

- `EnrichmentsSettingsView`

### `web/src/views/settings/FrigatePlusSettingsView.tsx`

- `FrigatePlusSettingsView`

### `web/src/views/settings/Go2RtcStreamsSettingsView.tsx`

- `normalizeStreams`
- `Go2RtcStreamsSettingsView`
- `RenameStreamDialog`
- `AddStreamDialog`
- `StreamCard`
- `StreamUrlEntry`

### `web/src/views/settings/MasksAndZonesView.tsx`

- `MasksAndZonesView`

### `web/src/views/settings/MediaSyncSettingsView.tsx`

- `MediaSyncSettingsView`

### `web/src/views/settings/MotionTunerView.tsx`

- `MotionTunerView`

### `web/src/views/settings/ObjectSettingsView.tsx`

- `ObjectSettingsView`
- `ObjectList`
- `AudioList`

### `web/src/views/settings/ProfilesView.tsx`

- `ProfilesView`

### `web/src/views/settings/RegionGridSettingsView.tsx`

- `RegionGridSettingsView`

### `web/src/views/settings/RolesView.tsx`

- `RolesView`

### `web/src/views/settings/SingleSectionPage.tsx`

- `SingleSectionPage`

### `web/src/views/settings/TriggerView.tsx`

- `TriggerView`

### `web/src/views/settings/UiSettingsView.tsx`

- `SwitchSettingRow`
- `ValueSettingRow`
- `UiSettingsView`

### `web/src/views/settings/UsersView.tsx`

- `UsersView`

### `web/src/views/settings/components/FrigatePlusCurrentModelSummary.tsx`

- `FrigatePlusCurrentModelSummary`

### `web/src/views/system/CameraMetrics.tsx`

- `CameraMetrics`

### `web/src/views/system/EnrichmentMetrics.tsx`

- `EnrichmentMetrics`

### `web/src/views/system/GeneralMetrics.tsx`

- `GeneralMetrics`

### `web/src/views/system/HealthMetrics.tsx`

- `HealthMetrics`

### `web/src/views/system/StorageMetrics.tsx`

- `StorageMetrics`
