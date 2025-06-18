<template>
  <main class="yaml-view-container">
    <nav class="nav-container">
      <div v-for="(category, index) in categories" :key="index">
        <a :href="category.link">{{ category.label }}</a>
      </div>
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
      <div class="form-section" v-for="(setting, index) in config.core" :key="index">
        <div v-if="setting.type === inputTypes.string" class="form-row">
          <label class="label" :for="'item-' + index">{{ setting.label }}</label>
          <input class="input" type="text" :id="'item-' + index" v-model="setting.value" />
        </div>
        <div v-if="setting.type === inputTypes.boolean" class="form-row">
          <label class="label" :for="'item-' + index">{{ setting.label }}</label>
          <label class="switch">
            <input v-model="setting.value" type="checkbox" />
            <span class="slider round"></span>
          </label>
        </div>
        <div v-if="setting.type === inputTypes.time" class="form-row">
          <label class="label" :for="'item-' + index">{{ setting.label }}</label>
          <select class="time" v-model="setting.value">
            <option :value="setting.value" selected>{{ setting.value }}</option>
            <template :key="option" v-for="option in timeOptions">
              <option :value="option">{{ option }}</option>
            </template>
          </select>
        </div>
      </div>
      <!-- Storage -->
      <h2 id="storage">Storage</h2>
      <div class="form-section" v-for="(setting, index) in config.storage" :key="index">
        <div class="form-row">
          <label class="label" :for="'item-' + index">{{ setting.label }}</label>
          <input class="input" type="text" :id="'item-' + index" v-model="setting.value" />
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

const categories = [
  { link: '#core-settings', label: 'Core Settings' },
  { link: '#storage', label: 'Storage' },
  { link: '#timeout-failures', label: 'Timeout & Failures' },
  { link: '#mqtt', label: 'MQTT' },
  { link: '#variables', label: 'Variables' },
];

const timeOptions = ['30 mins', '1 hour'];

const inputTypes = {
  string: 'string',
  time: 'time', // 0h0m0s
  boolean: 'boolean',
  number: 'number',
  array: 'array',
  OS: 'operating-system', // linux | darwin | windows | all
};
// the config object matches the hierarchy from flamenco-manager.yaml, making it easy to override and import
// For each of the sections: core, storage, timeoutFailures, mqtt, and variables:
// - name is copied verbatim from flamenco-manager.yaml
// - label is what's displayed on the user interface
// - value is the initial setting value from flamenco-manager.yaml or the updated user input
const dropdownOptions = {
  // DB check period, task/worker timeout
  shortTime: [
    { label: '1 Minute', value: '0h1m0s' }, // worker timeout
    { label: '5 Minutes', value: '0h5m0s' },
    { label: '10 Minutes', value: '0h10m0s' }, // task timeout, DB check period
  ],
  // GC maxAge & period
  longTime: [
    { label: '1 Day', value: '24h0m0s' }, // GC period
    { label: '1 Week', value: '168h0m0s' },
    { label: '1 Month', value: '744h0m0s' }, // GC maxAge
  ],
  number: [
    { label: '1', value: 1 },
    { label: '2', value: 2 },
    { label: '3', value: 3 },
  ],
};

const initialFormValues = {
  core: [
    { type: inputTypes.string, name: 'manager_name', label: 'Name', value: '' },
    { type: inputTypes.string, name: 'database', label: 'Database', value: '' },
    {
      type: inputTypes.time,
      name: 'database_check_period',
      label: 'Database Check Period',
      value: '30mins',
    },
    { type: inputTypes.string, name: 'listen', label: 'Listening IP and Port Number', value: '' },
    {
      type: inputTypes.boolean,
      name: 'autodiscoverable',
      label: 'Auto Discoverable',
      value: true,
    },
  ],
  storage: [
    {
      type: inputTypes.string,
      name: 'local_manager_storage_path',
      label: 'Local Manager Storage Path',
      value: '',
    },
    {
      type: inputTypes.string,
      name: 'shared_storage_path',
      label: 'Shared Storage Path',
      value: '',
    },
    {
      type: 'array',
      name: 'shaman',
      value: [
        { type: inputTypes.boolean, name: 'enabled', label: 'Enable Shaman Storage', value: false },
        {
          type: inputTypes.array,
          name: 'garbageCollect',
          label: 'Garbage Collect',
          value: [
            { type: 'string', name: 'period', label: 'Period', value: '' },
            { type: 'string', name: 'maxAge', label: 'Max Age', value: '' },
            { type: 'array', name: 'extraCheckoutPaths', label: 'Extra Checkout Paths', value: [] },
          ],
        },
      ],
    },
  ],
  timeoutFailures: [
    { name: 'task_timeout', label: 'Task Timeout', value: '' },
    { name: 'worker_timeout', label: 'Worker Timeout', value: '' },
    { name: 'blocklist_threshold', label: 'Blocklist Threshold', value: '' },
    {
      name: 'task_fail_after_softfail_count',
      label: 'Task Fail after Soft Fail Count',
      value: '',
    },
  ],
  // formatting back to .yaml will be a bit tricky for MQTT just bc of the nesting with mqtt and client
  mqtt: [
    { name: 'client', label: 'Enable MQTT Client', value: false }, // if broker || username || password
    { name: 'broker', label: 'Broker', value: '' },
    { name: 'clientID', label: 'Client ID', value: '' },
    { name: 'topic_prefix', label: 'Topic Prefix', value: '' },
    { name: 'username', label: 'Username', value: '' },
    { name: 'password', label: 'Password', value: '' },
  ],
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
  },
  data: () => ({
    // Make a deep copy so it can be compared to the original for isDirty check to work
    config: JSON.parse(JSON.stringify(initialFormValues)),
    timeOptions,
    inputTypes,
    categories,
  }),
  watch: {
    config: {
      handler(newValue, oldValue) {
        console.log(JSON.stringify(this.config, null, 2));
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

.input {
  flex: 1;
  height: 30px;
}

.label {
  width: 100%;
}

select.time {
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
  background-color: var(--color-background);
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
  box-shadow: 0 0 1px var(--color-accent-background);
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
