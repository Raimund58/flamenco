<template>
  <main class="yaml-view-container">
    <nav class="nav-container">
      <div v-for="category in categories" :key="category">
        <a :href="category.link">{{ category.label }}</a>
      </div>
      <!-- TODO: Add a "Reset to Defaults button" -->
      <button form="config-form" class="save-button" :disabled="!canSave()">Save</button>
    </nav>
    <aside class="side-container">
      <div class="dialog">
        <div class="dialog-content">
          <h2>YAML Config Editor</h2>
          <p>
            {{
              `This editor allows you to configure the
               settings for the Flamenco Server. These changes will directly 
               edit the`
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
        </div>
      </div>
    </aside>
    <form id="config-form" class="form-container" @submit.prevent="saveConfig">
      <h1 id="flamenco-manager-setup">Flamenco Manager Setup</h1>
      <!-- Core Settings -->
      <h2 id="core-settings">Core Settings</h2>
      <div class="form-section" v-for="(setting, key) in config.core" :key="key">
        <div v-if="setting.type === inputTypes.string" class="form-row">
          <label class="label" :for="key">{{ setting.label }}</label>
          <input type="text" :id="key" v-model="setting.value" />
        </div>
        <div v-if="setting.type === inputTypes.boolean" class="form-row">
          <label class="label">
            {{ setting.label }}
            <span class="switch">
              <input v-model="setting.value" type="checkbox" />
              <span class="slider round"></span>
            </span>
          </label>
        </div>
        <div v-if="setting.type === inputTypes.time" class="form-row">
          <label class="label" :for="key">
            {{ setting.label }}
          </label>
          <dropdown-select :options="timeOptions" v-model="setting.value" :id="key" />
        </div>
      </div>
      <!-- Storage -->
      <h2 id="storage">Storage</h2>
      <div class="form-section" v-for="(setting, key) in config.storage" :key="key">
        <div v-if="setting.type === inputTypes.string" class="form-row">
          <label class="label" :for="key">{{ setting.label }}</label>
          <input type="text" :id="key" v-model="setting.value" />
        </div>
        <!-- Shaman -->
        <div v-else class="form-section">
          <div v-for="(shamanSetting, key) in setting" :key="key">
            <div v-if="shamanSetting.type === inputTypes.boolean" class="form-row">
              <label class="label">
                {{ shamanSetting.label }}
                <span class="switch">
                  <input v-model="shamanSetting.value" type="checkbox" />
                  <span class="slider round"></span>
                </span>
              </label>
            </div>
            <!-- Shaman Garbage Collect -->
            <div v-else>
              <div
                class="form-section"
                v-for="(garbageCollectSetting, key) in shamanSetting"
                :key="key">
                <div v-if="garbageCollectSetting.type === inputTypes.time" class="form-row">
                  <label class="label" :for="key">{{ garbageCollectSetting.label }}</label>
                  <dropdown-select
                    :disabled="!config.storage.shaman.enabled.value"
                    :options="timeOptions"
                    v-model="garbageCollectSetting.value"
                    :id="key" />
                </div>
                <div v-if="garbageCollectSetting.type === inputTypes.string" class="form-row">
                  <label class="label" :for="key">{{ garbageCollectSetting.label }}</label>
                  <input
                    :disabled="!config.storage.shaman.enabled.value"
                    type="text"
                    :id="key"
                    v-model="garbageCollectSetting.value" />
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      <!-- Timeout & Failures -->
      <h2 id="storage">Timeout & Failures</h2>
      <div class="form-section" v-for="(setting, key) in config.timeoutFailures" :key="key">
        <div v-if="setting.type === inputTypes.time" class="form-row">
          <label class="label" :for="key">{{ setting.label }}</label>
          <dropdown-select :options="timeOptions" v-model="setting.value" :id="key" />
        </div>
        <div v-if="setting.type === inputTypes.number" class="form-row">
          <label class="label" :for="key">{{ setting.label }}</label>
          <dropdown-select :options="numberOptions" v-model="setting.value" :id="key" />
        </div>
      </div>
      <!-- MQTT -->
      <h2 id="storage">MQTT</h2>
      <div class="form-section" v-for="(setting, key) in config.mqtt" :key="key">
        <div v-if="setting.type === inputTypes.boolean" class="form-row">
          <label class="label">
            {{ setting.label }}
            <span class="switch">
              <input v-model="setting.value" type="checkbox" />
              <span class="slider round"></span>
            </span>
          </label>
        </div>
        <div v-else v-for="(setting, key) in setting" :key="key" class="form-section">
          <div v-if="setting.type === inputTypes.string" class="form-row">
            <label class="label" :for="key">{{ setting.label }}</label>
            <input
              :disabled="!config.mqtt.enabled.value"
              type="text"
              :id="key"
              v-model="setting.value" />
          </div>
        </div>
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

<script>
import NotificationBar from '@/components/footer/NotificationBar.vue';
import UpdateListener from '@/components/UpdateListener.vue';
import DropdownSelect from '@/components/DropdownSelect.vue';

const categories = [
  { link: '#core-settings', label: 'Core Settings' },
  { link: '#storage', label: 'Storage' },
  { link: '#timeout-failures', label: 'Timeout & Failures' },
  { link: '#mqtt', label: 'MQTT' },
  { link: '#variables', label: 'Variables' },
];

const timeOptions = {
  '0h1m0s': '1 Minute', // worker timeout
  '0h5m0s': '5 Minutes',
  '0h10m0s': '10 Minutes', // task timeout, DB check period
  '0h30m0s': '30 Minutes',
  '1h0m0s': '1 Hour',
  '24h0m0s': '1 Day', // GC period
  '168h0m0s': '1 Week',
  '744h0m0s': '1 Month', // GC maxAge
};

const numberOptions = {
  1: '1',
  2: '2',
  3: '3',
};

const inputTypes = {
  string: 'string',
  time: 'time', // 0h0m0s
  boolean: 'boolean',
  number: 'number',
  array: 'array',
  variables: 'variables', // custom obj
  OS: 'operating-system', // linux | darwin | windows | all
};

// the initialFormValues object matches the hierarchy from flamenco-manager.yaml, making it easy to override and import
// For each of the sections: core, storage, timeoutFailures, mqtt, and variables:
// - name is copied verbatim from flamenco-manager.yaml
// - label is what's displayed on the user interface
// - value is the initial setting value from flamenco-manager.yaml or the updated user input
const initialFormValues = {
  core: {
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
      value: '0h10m0s',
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
  },
  storage: {
    local_manager_storage_path: {
      type: inputTypes.string,
      label: 'Local Manager Storage Path',
      value: '.',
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
      }, // shamanSetting
      garbageCollect: {
        period: { type: inputTypes.time, label: 'Period', value: '24h0m0s' },
        maxAge: { type: inputTypes.time, label: 'Max Age', value: '744h0m0s' },
        extraCheckoutPaths: {
          // TODO: confirm if input should be values separated by commas, or have a UI that makes a row for each item
          type: inputTypes.string,
          label: 'Extra Checkout Paths',
          value: [],
        },
      },
    },
  },
  timeoutFailures: {
    task_timeout: {
      type: inputTypes.time,
      label: 'Task Timeout',
      value: '0h10m0s',
    },
    worker_timeout: {
      type: inputTypes.time,
      label: 'Worker Timeout',
      value: '0h1m0s',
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
  },
  // Don't include 'enabled' when formatting to .yaml
  mqtt: {
    enabled: { type: inputTypes.boolean, label: 'Enable MQTT Client', value: false }, // if broker && username && password && clientID && topic_prefix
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
  // formatting will be tricky bc of nesting w/ values
  variables: [
    {
      type: 'array',
      name: 'blender',
      label: 'Blender',
      value: [
        { type: inputTypes.OS, name: 'platform', label: 'Platform', value: '' }, // 'linux' | 'windows' | 'darwin' | 'all'
        { type: inputTypes.string, name: 'value', label: 'Path', value: '' },
      ],
    },
    {
      type: 'array',
      name: 'blenderArgs',
      label: 'Blender Args',
      value: [
        { type: inputTypes.OS, name: 'platform', label: 'Platform', value: '' }, // 'linux' | 'windows' | 'darwin' | 'all'
        { type: inputTypes.string, name: 'value', label: 'Path', value: '' },
      ],
    },
  ],
};

export default {
  name: 'YamlConfigView',
  components: {
    NotificationBar,
    UpdateListener,
    DropdownSelect,
  },
  data: () => ({
    // Make a deep copy so it can be compared to the original for isDirty check to work
    config: JSON.parse(JSON.stringify(initialFormValues)),
    timeOptions,
    inputTypes,
    categories,
    numberOptions,
  }),
  watch: {
    config: {
      handler(newValue, oldValue) {
        console.log(JSON.stringify(this.config.core, null, 2));
      },
      deep: true,
    },
  },
  computed: {
    isDirty() {
      // TODO: eventually replace with the config settings imported from the yaml file
      if (JSON.stringify(initialFormValues) !== JSON.stringify(this.config)) return true;
      return false;
    },
  },
  methods: {
    canSave() {
      // TODO: include checks for form validation
      return this.isDirty;
    },
    saveConfig() {
      console.log(JSON.stringify(this.config, null, 2));
    },
    // SocketIO connection event handlers:
    onSIOReconnected() {},
    onSIODisconnected(reason) {},
  },
};
</script>

<style scoped>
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
#timeoutFailures:target,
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
}
.yaml-view-container {
  /* border: 1px solid yellow; */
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
  /* min-height: calc(
    100vh - calc(var(--header-height) - var(--footer-height) - calc(var(--grid-gap) * -12))
    ); */
  /* max-height: 100%; */
  /* max-width: 100vw; */
}

.side-container {
  /* border: 1px solid pink; */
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
.form-container {
  /* border: 1px solid green; */
  display: flex;
  flex-direction: column;
  align-items: start;
  grid-area: main;
  margin: 25px 25px 25px 0px;

  background-color: var(--color-background-column);
  border-radius: var(--border-radius);
  padding: 25px 75px;
}

.form-section {
  display: flex;
  flex-direction: column;
  width: 100%;
  max-width: 600px;
}

.form-row {
  /* border: 1px solid red; */
  display: flex;
  align-items: start;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 25px;
  width: 100%;
}

input {
  flex: 1;
  height: 30px;
}

input:disabled {
  background-color: var(--color-background-column);
}

.label {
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
