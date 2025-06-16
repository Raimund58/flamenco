---
title: Manager Configuration
weight: 3
---

Flamenco Manager reads its configuration from `flamenco-manager.yaml`, located
next to the `flamenco-manager` executable. The previous chapters
([Shared Storage][shared-storage] and [Variables][variables]) also described parts of
that configuration file.

[shared-storage]: {{< ref "shared-storage" >}}
[variables]: {{< ref "usage/variables/multi-platform" >}}
[shaman]: {{< ref "usage/shared-storage/shaman.md" >}}
[garbage-collection]: {{< ref "usage/shared-storage/shaman.md#garbage-collection" >}}
[mqtt]: {{< ref "usage/manager-configuration/mqtt.md" >}}
[variables]: {{< ref "usage/variables" >}}

## Example Configuration

This is an example `flamenco-manager.yaml` file:

```yaml
_meta:
  version: 3

# Core settings
manager_name: Flamenco Manager
database: flamenco-manager.sqlite
listen: :8080
autodiscoverable: true

# Storage
local_manager_storage_path: ./flamenco-manager-storage
shared_storage_path: /path/to/storage
shaman:
  enabled: true
  garbageCollect:
    period: 24h0m0s
    maxAge: 744h0m0s
    extraCheckoutPaths: []

# Timeout & Failures
task_timeout: 10m0s
worker_timeout: 1m0s
blocklist_threshold: 3
task_fail_after_softfail_count: 3

# Variables
variables:
  blender:
    values:
      - platform: linux
        value: blender
      - platform: windows
        value: blender
      - platform: darwin
        value: blender
  blenderArgs:
    values:
      - platform: all
        value: -b -y

# MQTT Configuration
mqtt:
  client:
    broker: 'tcp://mqttserver.local:1883'
    username: 'username'
    password: 'your-password-here'
    topic_prefix: flamenco
```

The usual way to create a configuration file is simply by starting Flamenco
Manager. If there is no config file yet, it will start the setup assistant to
create one. If for any reasons the setup assistant is not usable for you, you
can use the above example to create `flamenco-manager.yaml` yourself.

## Configuration Definitions

[YAML syntax](https://spacelift.io/blog/yaml#basic-yaml-syntax) uses one of the following:

- Maps
- Arrays
- Literals (strings, numbers, booleans, etc.)

Each setting is defined below.

### Core Settings

`manager_name` string
The name of the Flamenco Manager.

`database` string
The file path for the SQLite database.

`listen` string
The IP and port (i.e. `:8080`, `192.168.0.1:8080`, or `[::]:8080`) to listen to for running Flamenco Manager application.

`autodiscoverable` boolean
Whether or not the manager is discoverable by other workers in the same network.

### Storage

`local_manager_storage_path` string
The path where the Manager stores its files (logs, last-rendered images, etc.).

`shared_storage_path` string
The [Shared Storage][shared-storage] path where files shared between Manager and Worker(s) live (_.blend_ files of a render job).

`shaman` map
The configuration for enabling and garbage collecting the [Shaman Storage System][shaman].

`enabled` boolean
Whether or not to use the Shaman Storage System.

`garbageCollect` map
The configuration for [garbage collection][garbage-collection] on files in the Shaman Storage System.

`period` string in format of 0h0m0s
The period of time determining the frequency of garbage collection performed on file store.

`maxAge` string in format of 0h0m0s
The minimum lifespan of files required in order to be garbage collected.

`extraCheckoutPaths` array of string
The paths to check for symlinks before garbage collecting files.

The exact structure for `shaman` follows:

```yaml
shaman:
  enabled: boolean
  garbageCollect:
    period: ''
    maxAge: ''
    extraCheckoutPaths: []
```

### Timeout & Failures

`task_timeout` string in format of 0h0m0s
The amount of time given to retry accessing a task before timing out.

`worker_timeout` string in format of 0h0m0s
The amount of time alotted to retry accessing a worker before timing out.

`blocklist_threshold` number
The number of failures allowed on a task before banning a worker from that task type on that job.

`task_fail_after_softfail_count` number
The number of workers allowed to have failed a task before hard-failing the task.

### Variables

`variables` map of map
The two-way variables to be used for specific operating systems.

`<variable-name>` map
The variable (i.e. `blender` or `blenderArgs`) to be defined.

`values` array of map
The list of variable values with their respective platform to be used.

`platform` 'linux' | 'windows' | 'darwin' | 'all'
The platform related to the variable value.

`value` string
The contents for the variable.

The exact structure for `variables` follows:

```yaml
variables:
  <variable-name>:
    values:
      - platform: 'linux' | 'windows' | 'darwin' | 'all'
        value: ""
```

For more information, see
[Variables][variables].

### MQTT Configuration

This section is completely optional. If you do not know what it's for, just leave it out.

`mqtt` map
The configuration for MQTT broker and client.

`client` map
The configuration for the broker and client.

`broker` string
The URL for the MQTT server.

`username` string
The username of the broker/client.

`password` string
The password of the broker/client.

`topic_prefix` string
The word to prefix each topic (i.e. `flamenco`).

The exact structure for `mqtt` follows:

```yaml
mqtt:
  client:
    broker: ''
    username: ''
    password: ''
    topic_prefix: ''
```

For more information about the built-in MQTT client, see
[Manager Configuration: MQTT][mqtt].
