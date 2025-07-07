<script>
import NotificationBar from '@/components/footer/NotificationBar.vue';
import UpdateListener from '@/components/UpdateListener.vue';
import DropdownSelect from '@/components/DropdownSelect.vue';
import { MetaApi } from '@/manager-api';
import { getAPIClient } from '@/api-client';

const timeOptions = {
  '1m0s': '1 Minute', // worker timeout
  '5m0s': '5 Minutes',
  '10m0s': '10 Minutes', // task timeout, DB check period
  '30m0s': '30 Minutes',
  '1h0m0s': '1 Hour',
  '24h0m0s': '1 Day', // GC period
  '168h0m0s': '1 Week',
  '744h0m0s': '1 Month', // GC maxAge
};

const platformOptions = {
  darwin: 'Darwin (MacOS)',
  windows: 'Windows',
  linux: 'Linux',
  all: 'All Operating Systems',
};

const audienceOptions = {
  all: 'All',
  users: 'Users',
  workers: 'Workers',
};

const inputTypes = {
  string: 'string', // input type=string
  time: 'time', // dropdown
  boolean: 'boolean', // switch checkbox
  number: 'number', // input type=number
  platform: 'Platform', // dropdown
  audience: 'Audience', // dropdown
};

const inputsByCategory = {
  core: ['manager_name', 'database', 'database_check_period', 'listen', 'autodiscoverable'],
  storage: ['local_manager_storage_path', 'shared_storage_path', 'shaman'],
  timeoutFailures: [
    'task_timeout',
    'worker_timeout',
    'blocklist_threshold',
    'task_fail_after_softfail_count',
  ],
  // mqtt, variables, and storage.shaman have nesting that needs special handling
};

const categories = [
  { link: '#core-settings', label: 'Core Settings' },
  { link: '#storage', label: 'Storage' },
  { link: '#timeout-failures', label: 'Timeout & Failures' },
  { link: '#mqtt', label: 'MQTT' },
  { link: '#variables', label: 'Variables' },
];

// the initialFormValues object matches the hierarchy from flamenco-manager.yaml, making it easy to override and import
// For each of the sections: core, storage, timeout-failures, mqtt, and variables:
// - type is the expected input type that determines which input component to render
// - label is what's displayed on the user interface
// - value is the setting value (from flamenco-manager.yaml or user input)
const initialFormValues = {
  _meta: {
    version: null,
  },
  // Core
  manager_name: {
    type: inputTypes.string,
    label: 'Name',
    value: 'Flamenco',
  },
  database: {
    type: inputTypes.string,
    label: 'Database',
    value: 'flamenco-manager.sqlite',
  },
  database_check_period: {
    type: inputTypes.time,
    label: 'Database Check Period',
    value: '10m0s',
  },
  listen: {
    type: inputTypes.string,
    label: 'Listening IP and Port Number',
    value: ':8080',
  },
  autodiscoverable: {
    type: inputTypes.boolean,
    label: 'Auto Discoverable',
    value: true,
  },

  // Storage
  local_manager_storage_path: {
    type: inputTypes.string,
    label: 'Local Manager Storage Path',
    value: './flamenco-manager-storage',
  },
  shared_storage_path: {
    type: inputTypes.string,
    label: 'Shared Storage Path',
    value: '',
  },
  shaman: {
    enabled: {
      type: inputTypes.boolean,
      label: 'Enable Shaman Storage',
      value: true,
    },
    garbageCollect: {
      period: { type: inputTypes.time, label: 'Period', value: '24h0m0s' },
      maxAge: { type: inputTypes.time, label: 'Max Age', value: '744h0m0s' },
    },
  },

  // Timeout Failures
  task_timeout: {
    type: inputTypes.time,
    label: 'Task Timeout',
    value: '10m0s',
  },
  worker_timeout: {
    type: inputTypes.time,
    label: 'Worker Timeout',
    value: '1m0s',
  },
  blocklist_threshold: {
    type: inputTypes.number,
    label: 'Blocklist Threshold',
    value: 3,
  },
  task_fail_after_softfail_count: {
    type: inputTypes.number,
    label: 'Task Fail after Soft Fail Count',
    value: 3,
  },

  // MQTT
  mqtt: {
    // Don't include 'enabled' when formatting to .yaml
    enabled: { type: inputTypes.boolean, label: 'Enable MQTT Client', value: false },
    client: {
      broker: { type: inputTypes.string, label: 'Broker', value: '' },
      clientID: { type: inputTypes.string, label: 'Client ID', value: 'flamenco' },
      topic_prefix: {
        type: inputTypes.string,
        label: 'Topic Prefix',
        value: 'flamenco',
      },
      username: { type: inputTypes.string, label: 'Username', value: '' },
      password: { type: inputTypes.string, label: 'Password', value: '' },
    },
  },

  // Variables
  variables: {
    blender: {
      values: [
        {
          platform: { type: inputTypes.platform, label: 'Platform', value: 'linux' },
          audience: { type: inputTypes.audience, label: 'Audience', value: 'all' },
          value: { type: inputTypes.string, label: 'Value', value: 'blender' },
        },
        {
          platform: { type: inputTypes.platform, label: 'Platform', value: 'windows' },
          audience: { type: inputTypes.audience, label: 'Audience', value: 'all' },
          value: { type: inputTypes.string, label: 'Value', value: 'blender.exe' },
        },
        {
          platform: { type: inputTypes.platform, label: 'Platform', value: 'darwin' },
          audience: { type: inputTypes.audience, label: 'Audience', value: 'all' },
          value: { type: inputTypes.string, label: 'Value', value: 'blender' },
        },
      ],
    },
    blenderArgs: {
      values: [
        {
          audience: { type: inputTypes.audience, label: 'Audience', value: 'all' },
          platform: { type: inputTypes.platform, label: 'Platform', value: 'all' },
          value: { type: inputTypes.string, label: 'Value', value: '-b -y' },
        },
      ],
    },
  },
};

export default {
  name: 'ConfigurationSettingsView',
  components: {
    NotificationBar,
    UpdateListener,
    DropdownSelect,
  },
  data: () => ({
    // Make a deep copy so it can be compared to the original for isDirty check to work
    config: JSON.parse(JSON.stringify(initialFormValues)),
    originalConfig: JSON.parse(JSON.stringify(initialFormValues)),
    newVariable: '',
    metaAPI: new MetaApi(getAPIClient()),

    // Static data
    inputTypes,
    timeOptions,
    platformOptions,
    audienceOptions,
    categories,
    inputsByCategory,
  }),
  created() {
    this.importConfig();
  },
  watch: {
    config: {
      handler(newValue, oldValue) {
        // console.log(JSON.stringify(this.config, null, 2));
      },
      deep: true, // required to see if nested changes occur within the object
    },
  },
  computed: {
    isDirty() {
      if (JSON.stringify(this.originalConfig) !== JSON.stringify(this.config)) return true;
      return false;
    },
  },
  methods: {
    handleAddVariable() {
      // add a new variable with a blank config
      if (!this.newVariable) return;

      this.config.variables = {
        ...this.config.variables,
        [this.newVariable]: {
          values: [
            {
              platform: { type: inputTypes.platform, label: 'Platform', value: '' },
              audience: { type: inputTypes.platform, label: 'Audience', value: '' },
              value: { type: inputTypes.string, label: 'Value', value: '' },
            },
          ],
        },
      };

      this.newVariable = '';
    },
    handleDeleteVariable(variableName) {
      // remove the variable and its configs entirely
      delete this.config.variables[variableName];
    },
    handleAddVariableConfig(variableName) {
      // add a blank config for the specified variable
      this.config.variables[variableName].values.push({
        platform: { type: inputTypes.platform, label: 'Platform', value: '' },
        audience: { type: inputTypes.platform, label: 'Audience', value: '' },
        value: { type: inputTypes.string, label: 'Value', value: '' },
      });
    },
    handleDeleteVariableConfig(variableName, index) {
      // remove the config for the specified variable
      this.config.variables[variableName].values.splice(index, 1);

      // if there are no configs left for that variable, delete the whole variable entry
      if (!this.config.variables[variableName].values.length) {
        this.handleDeleteVariable(variableName);
      }
    },
    canSave() {
      // TODO: include checks for form validation
      return this.isDirty;
    },
    /**
     * Returns the form values as an object ready to be exported to the backend config
     */
    exportConfig() {
      const configKeys = Object.keys(this.config);
      const configToSave = {};

      configKeys.forEach((key) => {
        if (key === 'mqtt') {
          const { broker, clientID, topic_prefix, username, password } = this.config.mqtt.client;

          configToSave.mqtt = {
            client: {
              broker: broker.value,
              clientID: clientID.value,
              topic_prefix: topic_prefix.value,
              username: username.value,
              password: password.value,
            },
          };
        } else if (key === 'shaman') {
          const { period, maxAge } = this.config.shaman.garbageCollect;
          const { enabled } = this.config.shaman;

          configToSave.shaman = {
            enabled: enabled.value,
            garbageCollect: {
              period: period.value,
              maxAge: maxAge.value,
            },
          };
        } else if (key === 'variables') {
          configToSave.variables = {};

          // This needs to be dynamic, as variable names and the amount of entries for each are not fixed
          Object.keys(this.config.variables).forEach((variable) => {
            configToSave.variables[variable] = { values: [] };
            this.config[key][variable].values.forEach((entry, index) => {
              configToSave.variables[variable].values.push({});
              Object.keys(entry).forEach((entryKey) => {
                const formValue = this.config.variables[variable].values[index][entryKey].value;

                // all for audience attribute is default, so no need to save the value
                if (entryKey === 'audience' && formValue === 'all') {
                  return;
                }
                configToSave.variables[variable].values[index][entryKey] = formValue;
              });
            });
          });
        } else if (key === '_meta') {
          // TODO: grab the current yaml version (instead of copying it) and set _meta.version
          configToSave._meta = this.config._meta;
        } else {
          // Set the flat values
          configToSave[key] = this.config[key].value;
        }
      });

      return configToSave;
    },
    /**
     * Exports the form config and overwrites the existing flamenco-manager.yaml
     */
    saveConfig() {
      const configToSave = this.exportConfig();
      // this.config._meta.version = 3;

      // TODO: actually save to the existing .yaml file, or create a new one with the specified settings
      this.metaAPI.updateConfigurationFile(configToSave);
    },
    /**
     * Resets the form to default settings
     */
    resetToDefault() {
      this.config = JSON.parse(JSON.stringify(initialFormValues));
    },
    /**
     * Imports the config from the backend and populates the form values
     */
    async importConfig() {
      const existingConfig = await this.getYamlConfig();

      const configKeys = Object.keys(existingConfig);
      configKeys.forEach((key) => {
        // Set the nested values
        if (key === 'mqtt') {
          Object.keys(this.config.mqtt.client).forEach(
            (nestedKey) =>
              (this.config.mqtt.client[nestedKey].value = existingConfig.mqtt.client[nestedKey])
          );
        } else if (key === 'shaman') {
          this.config.shaman.enabled.value = existingConfig.shaman.enabled;

          Object.keys(this.config.shaman.garbageCollect).forEach(
            (nestedKey) =>
              (this.config.shaman.garbageCollect[nestedKey].value =
                existingConfig.shaman.garbageCollect[nestedKey])
          );
        } else if (key === 'variables') {
          Object.keys(existingConfig.variables).forEach((variable) => {
            this.config.variables[variable] = { values: [] };
            existingConfig.variables[variable].values.forEach((entry, index) => {
              this.config.variables[variable].values.push({});
              Object.keys(entry).forEach((entryKey) => {
                this.config.variables[variable].values[index][entryKey] = {
                  value:
                    existingConfig.variables[variable].values[index][entryKey] ??
                    (entryKey === 'audience' ? 'all' : ''), // audience.all is default, so convert non-entry to 'all'
                  label: inputTypes[entryKey] ?? 'Value',
                  type: inputTypes[entryKey] ?? inputTypes.string,
                };
              });
            });
          });
        } else if (key === '_meta') {
          this.config._meta = existingConfig._meta;
        } else {
          // Set the flat values
          this.config[key].value = existingConfig[key];
        }
      });

      // make a copy to use for isDirty check
      this.originalConfig = JSON.parse(JSON.stringify(this.config));
      return existingConfig;
    },
    /**
     * Retrieve the config from flamenco-manager.yaml
     */
    async getYamlConfig() {
      const config = await this.metaAPI.getConfigurationFile();
      return config;
    },
    // SocketIO connection event handlers:
    onSIOReconnected() {},
    onSIODisconnected(reason) {},
  },
};
</script>

<template>
  <main class="yaml-view-container">
    <nav class="nav-container">
      <div v-for="category in categories" :key="category">
        <a :href="category.link">{{ category.label }}</a>
      </div>
      <!-- TODO: Add a "Reset to Defaults button" -->
      <button form="config-form" class="save-button" :disabled="!canSave()" @click="saveConfig()">
        Save
      </button>
    </nav>
    <aside class="side-container">
      <div class="dialog">
        <div class="dialog-content">
          <h2>Configuration Settings</h2>
          <p>
            {{
              `This editor allows you to configure the settings for the Flamenco Server. These changes will directly edit the`
            }}
            <span class="file-name">
              {{ `flamenco-manager.yaml` }}
            </span>
            {{ `file. For more information, see` }}
            <a class="link" href="https://flamenco.blender.org/usage/manager-configuration/">{{
              `Manager Configuration`
            }}</a>
            <span>
              {{ `.` }}
            </span>
          </p>
          <button form="config-form" class="save-button" @click="resetToDefault()">
            Reset To Default
          </button>
          <button form="config-form" class="save-button" @click="importConfig()">
            Import From YAML
          </button>
        </div>
        <!-- TODO: add attribute descriptions when onFocus -->
      </div>
    </aside>
    <form id="config-form" class="form-container" @submit.prevent="">
      <h1 id="flamenco-manager-setup">Flamenco Manager Setup</h1>
      <!-- Core Settings -->
      <h2 id="core-settings">Core Settings</h2>
      <div class="form-section">
        <template v-for="setting in inputsByCategory.core" :key="'core' + setting">
          <div v-if="config[setting].type === inputTypes.string" class="form-row">
            <label :for="'core' + setting">{{ config[setting].label }}</label>
            <input type="text" :id="'core' + setting" v-model="config[setting].value" />
          </div>
          <div v-if="config[setting].type === inputTypes.boolean" class="form-row">
            <label class="form-switch-row">
              <span>{{ config[setting].label }}</span>
              <span class="switch">
                <input v-model="config[setting].value" type="checkbox" />
                <span class="slider round"></span>
              </span>
            </label>
            <p>
              {{
                `This enables the autodiscovery. The manager uses UPnP/SSDP to broadcast its location on the network so it can be discovered by workers. Enabled by default.`
              }}
            </p>
          </div>
          <div v-if="config[setting].type === inputTypes.time" class="form-row">
            <label :for="'core' + setting">
              {{ config[setting].label }}
            </label>
            <dropdown-select
              :options="timeOptions"
              v-model="config[setting].value"
              :id="'core' + setting" />
          </div>
        </template>
      </div>
      <!-- Storage -->
      <h2 id="storage">Storage</h2>
      <div class="form-section">
        <template v-for="setting in inputsByCategory.storage" :key="'storage' + setting">
          <div v-if="config[setting].type === inputTypes.string" class="form-row">
            <label :for="'storage' + setting">{{ config[setting].label }}</label>
            <input type="text" :id="'storage' + setting" v-model="config[setting].value" />
          </div>
          <!-- Shaman -->
          <template v-else>
            <h3>Shaman Storage</h3>
            <template v-for="(shamanSetting, key) in config.shaman" :key="key">
              <div v-if="shamanSetting.type === inputTypes.boolean" class="form-row">
                <label class="form-switch-row">
                  <span>{{ shamanSetting.label }}</span>
                  <span class="switch">
                    <input v-model="shamanSetting.value" type="checkbox" />
                    <span class="slider round"></span>
                  </span>
                </label>
                <p>
                  {{
                    `Shaman is a file storage server built into Flamenco Manager. It accepts uploaded files via HTTP, and stores them based on their SHA256-checksum and their file length. It can recreate directory structures by symlinking those files. Effectively, it ensures that when you create a new render job, you only have to upload files that are new or have changed.
                  
                    Note that Shaman uses symlinking, and thus is incompatible with platforms or storage systems that do not support symbolic links.
                    
                    For more information, see`
                  }}
                  <a class="link" href="https://flamenco.blender.org/usage/shared-storage/shaman/"
                    >{{ `Shaman Storage System` }}
                  </a>
                  <span>
                    {{ `.` }}
                  </span>
                </p>
              </div>
              <!-- Shaman Garbage Collect -->
              <template v-else>
                <span :class="{ hidden: !config.shaman.enabled.value }"
                  >Garbage Collection Settings</span
                >
                <template
                  v-for="(garbageCollectSetting, key) in shamanSetting"
                  :key="'garbageCollect' + key">
                  <div
                    :class="{
                      hidden: !config.shaman.enabled.value,
                      'form-row': config.shaman.enabled.value,
                    }"
                    v-if="garbageCollectSetting.type === inputTypes.time">
                    <label :for="'garbageCollect' + key">{{ garbageCollectSetting.label }}</label>
                    <dropdown-select
                      :disabled="!config.shaman.enabled.value"
                      :options="timeOptions"
                      v-model="garbageCollectSetting.value"
                      :id="'garbageCollect' + key" />
                  </div>
                </template>
              </template>
            </template>
          </template>
        </template>
      </div>
      <!-- Timeout & Failures -->
      <h2 id="timeout-failures">Timeout & Failures</h2>
      <div class="form-section">
        <template
          v-for="setting in inputsByCategory.timeoutFailures"
          :key="'timeoutFailures' + setting">
          <div v-if="config[setting].type === inputTypes.time" class="form-row">
            <label :for="'timeoutFailures' + setting">{{ config[setting].label }}</label>
            <dropdown-select
              :options="timeOptions"
              v-model="config[setting].value"
              :id="'timeoutFailures' + setting" />
          </div>
          <div v-if="config[setting].type === inputTypes.number" class="form-row">
            <label :for="'timeoutFailures' + setting">{{ config[setting].label }}</label>
            <input
              type="number"
              min="0"
              v-model="config[setting].value"
              :id="'timeoutFailures' + setting" />
          </div>
        </template>
      </div>
      <!-- MQTT -->
      <h2 id="mqtt">MQTT</h2>
      <div class="form-section">
        <template v-for="(setting, key) in config.mqtt" :key="key">
          <div v-if="setting.type === inputTypes.boolean" class="form-row">
            <label class="form-switch-row">
              {{ setting.label }}
              <span class="switch">
                <input v-model="setting.value" type="checkbox" />
                <span class="slider round"></span>
              </span>
            </label>
            <p>
              {{
                `Flamenco Manager can send its internal events to an MQTT broker. Other MQTT clients can listen to those events, in order to respond to what happens on the render farm.

                For more information about the built-in MQTT client, see`
              }}
              <a class="link" href="https://flamenco.blender.org/usage/manager-configuration/mqtt/"
                >{{ `Manager Configuration: MQTT` }}
              </a>
              <span>
                {{ `.` }}
              </span>
            </p>
          </div>
          <!-- TODO: hide inputs in a drawer if disabled -->
          <template v-else-if="key === 'client'">
            <template v-for="(clientSetting, key) in setting" :key="key">
              <div
                v-if="clientSetting.type === inputTypes.string"
                :class="{
                  hidden: !config.mqtt.enabled.value,
                  'form-row': config.mqtt.enabled.value,
                }">
                <label :for="key">{{ clientSetting.label }}</label>
                <input
                  :disabled="!config.mqtt.enabled.value"
                  type="text"
                  :id="key"
                  v-model="clientSetting.value" />
              </div>
            </template>
          </template>
        </template>
      </div>
      <!-- Variables -->
      <h2 id="variables">Variables</h2>
      <div class="form-row">
        <div class="form-variable-row">
          <input placeholder="variableName" type="text" :id="newVariable" v-model="newVariable" />
          <button @click="handleAddVariable">Add Variable</button>
        </div>
      </div>
      <div
        class="form-variable-section"
        v-for="(variable, variableName) in config.variables"
        :key="variableName">
        <div class="form-variable-header">
          <h3>
            <pre>{{ variableName }}</pre>
          </h3>
          <button @click="handleDeleteVariable(variableName)">Delete</button>
        </div>
        <div class="form-variable-row" v-for="(entry, index) in variable.values" :key="index">
          <div class="form-row">
            <label :for="variableName + index + 'value'">{{ entry.value.label }}</label>
            <input
              required
              type="text"
              :id="variableName + index + 'value'"
              v-model="entry.value.value" />
          </div>
          <div class="form-row-secondary">
            <label :for="variableName + index + 'platform'">{{ entry.platform.label }}</label>
            <dropdown-select
              :options="platformOptions"
              v-model="entry.platform.value"
              :id="variableName + index + 'platform'" />
          </div>
          <div class="form-row-secondary">
            <label :for="variableName + index + 'audience'">{{ entry.audience.label }}</label>
            <dropdown-select
              :options="audienceOptions"
              v-model="entry.audience.value"
              :id="variableName + index + 'audience'" />
          </div>
          <button @click="handleDeleteVariableConfig(variableName, index)">Delete</button>
        </div>
        <button @click="handleAddVariableConfig(variableName)">Add</button>
      </div>
    </form>
  </main>

  <!-- TODO: Add main subscription -->
  <footer class="app-footer">
    <notification-bar />
    <update-listener
      ref="updateListener"
      mainSubscription=""
      @sioReconnected="onSIOReconnected"
      @sioDisconnected="onSIODisconnected" />
  </footer>
</template>

<style scoped>
.hidden {
  display: none;
}
.file-name {
  font-style: italic;
}
.link {
  text-decoration: underline;
}
#core-settings,
#storage,
#timeout-failures,
#mqtt,
#variables {
  scroll-margin-top: 75px;
}
#core-settings:target,
#storage:target,
#timeout-failures:target,
#mqtt:target,
#variables:target {
  color: var(--color-accent-text);
}
.save-button {
  background-color: var(--color-accent-background);
  color: var(--color-accent);
  padding: 5px 64px;
  border-radius: 2px;
  margin-left: auto;
  border: 2px solid var(--color-accent-background);
}
.save-button:hover {
  color: var(--color-accent-text);
  /* background-color: var(--color-accent-hue); */
  border: 2px solid var(--color-accent);
}
.save-button:active {
  color: var(--color-accent-text);
  background-color: var(--color-accent-hue);
  border: 2px solid var(--color-accent);
}

p {
  line-height: 1.5;
  color: var(--color-text-hint);
  margin: 0;
  white-space: pre-line;
}

button {
  height: 35px;
}
.nav-container {
  position: sticky;
  top: 0;
  height: 35px;
  grid-area: header;
  gap: 25px;
  display: flex;
  flex-direction: row;
  align-items: center;
  justify-content: center;
  background-color: var(--color-background-column);
  padding: 2px 10px;
  z-index: 100;
}
.yaml-view-container {
  grid-column-end: col-3;
  grid-column-start: col-1;

  display: grid;
  grid-gap: var(--grid-gap);
  grid-template-areas:
    'header header'
    'side main'
    'footer footer';
  grid-template-columns: minmax(250px, 400px) minmax(500px, 1fr);
  grid-template-rows: 35px 1fr;
}

.side-container {
  grid-area: side;
}
.dialog {
  background-color: var(--color-background-column);
  border-radius: var(--border-radius);
  margin: 25px;
  min-height: calc(100vh - 35px - var(--header-height) - var(--footer-height) - 100px);
  position: sticky;
  top: 60px;
  padding: 30px;
  flex: 1;
}
.dialog-content {
  display: flex;
  flex-direction: column;
  align-items: start;
  justify-content: start;
  gap: 25px;
}
.form-container {
  display: flex;
  flex-direction: column;
  align-items: start;
  grid-area: main;
  margin: 25px 25px 25px 0px;
  max-width: 600px;

  background-color: var(--color-background-column);
  border-radius: var(--border-radius);
  padding: 25px 75px;
}

h2 {
  margin: 25px 0 25px 0;
}

h3 {
  margin: 25px 0 0 0;
}

.form-section {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 600px;
  gap: 25px;
  margin-bottom: 50px;
}

.form-row {
  display: flex;
  align-items: start;
  flex-direction: column;
  gap: 8px;
  width: 100%;
}

.form-variable-section {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 600px;
  margin-bottom: 25px;
}

.form-variable-row {
  display: flex;
  flex-direction: row;
  align-items: end;
  margin-bottom: 15px;
  gap: 25px;
  width: 100%;
}

.form-variable-header {
  display: flex;
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  margin: 25px 0 5px 0;
}

.form-variable-header h3 {
  margin: 0;
}

.form-switch-row {
  display: flex;
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
  width: 100%;
}

.form-row-secondary {
  display: flex;
  align-items: start;
  flex-direction: column;
  gap: 8px;
}

input {
  flex: 1;
}

input[type='number'] {
  max-width: 75px;
}

input:disabled {
  background-color: var(--color-background-column);
}

label {
  width: 100%;
}

/* The switch - the box around the slider */
.switch {
  position: relative;
  display: inline-block;
  width: 52px;
  height: 30px;
}

/* Hide default HTML checkbox */
.switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

/* The slider */
.slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: var(--color-text-muted);
  border: var(--border-width) solid var(--border-color);
  -webkit-transition: 0.4s;
  transition: 0.4s;
}

.slider:before {
  position: absolute;
  content: '';
  height: 20px;
  width: 20px;
  left: 4px;
  bottom: 3px;
  background-color: white;
  -webkit-transition: 0.4s;
  transition: 0.4s;
}

input:checked + .slider {
  background-color: var(--color-accent);
}

input:focus + .slider {
  box-shadow: 0 0 1px var(--color-accent);
  border: var(--border-width) solid white;
}

input:checked + .slider:before {
  -webkit-transform: translateX(20px);
  -ms-transform: translateX(20px);
  transform: translateX(20px);
}

/* Rounded sliders */
.slider.round {
  border-radius: 34px;
}

.slider.round:before {
  border-radius: 50%;
}
</style>
