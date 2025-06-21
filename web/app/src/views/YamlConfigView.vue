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
      <div class="form-section" v-for="setting in config.core" :key="setting.name">
        <div v-if="setting.type === inputTypes.string" class="form-row">
          <label class="label" :for="setting.name">{{ setting.label }}</label>
          <input class="input" type="text" :id="setting.name" v-model="setting.value" />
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
          <label class="label" :for="setting.name">{{ setting.label }}</label>
          <select class="time" :id="setting.name" v-model="setting.value">
            <option
              v-if="!Object.keys(timeOptions).includes(setting.value)"
              :value="setting.value"
              selected>
              <!-- need to convert any times that don't exist in timeOptions -->
              {{ setting.value }}
            </option>
            <template :key="time" v-for="time in Object.keys(timeOptions)">
              <option :value="time">{{ timeOptions[time] }}</option>
            </template>
          </select>
        </div>
      </div>
      <!-- Storage -->
      <h2 id="storage">Storage</h2>
      <div class="form-section" v-for="(setting, index) in config.storage" :key="index">
        <div v-if="setting.type === inputTypes.string" class="form-row">
          <label class="label" :for="'item-' + index">{{ setting.label }}</label>
          <input class="input" type="text" :id="'item-' + index" v-model="setting.value" />
        </div>
        <div v-if="setting.type === inputTypes.shaman" class="form-row">
          <div v-for="(shamanSetting, index) in setting.value" :key="index">
            <div v-if="shamanSetting.type === inputTypes.boolean">
              <label class="label">
                {{ shamanSetting.label }}
                <span class="switch">
                  <input v-model="shamanSetting.value" type="checkbox" />
                  <span class="slider round"></span>
                </span>
              </label>
            </div>
            <div v-else>
              <div
                class="form-section"
                v-for="(garbageCollectSetting, index) in shamanSetting.value"
                :key="index">
                <div v-if="garbageCollectSetting.type === inputTypes.string" class="form-row">
                  <label class="label" :for="garbageCollectSetting.name">{{
                    garbageCollectSetting.label
                  }}</label>
                  <input
                    class="input"
                    type="text"
                    :id="garbageCollectSetting.name"
                    v-model="garbageCollectSetting.value" />
                </div>
                <div v-if="garbageCollectSetting.type === inputTypes.time" class="form-row">
                  <label class="label" :for="garbageCollectSetting.name">{{
                    garbageCollectSetting.label
                  }}</label>
                  <select
                    :id="garbageCollectSetting.name"
                    class="time"
                    v-model="garbageCollectSetting.value">
                    <option
                      v-if="!Object.keys(timeOptions).includes(garbageCollectSetting.value)"
                      :value="garbageCollectSetting.value"
                      selected>
                      <!-- need to convert any times that don't exist in the timeOptions -->
                      {{ garbageCollectSetting.value }}
                    </option>
                    <template :key="time" v-for="time in Object.keys(timeOptions)">
                      <option :value="time">{{ timeOptions[time] }}</option>
                    </template>
                  </select>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      <!-- Timeout & Failures -->
      <h2 id="storage">Timeout & Failures</h2>
      <div class="form-section" v-for="(setting, index) in config.timeoutFailures" :key="index">
        <div v-if="setting.type === inputTypes.time" class="form-row">
          <label class="label" :for="setting.name">{{ setting.label }}</label>
          <select class="time" :id="setting.name" v-model="setting.value">
            <option
              v-if="!Object.keys(timeOptions).includes(setting.value)"
              :value="setting.value"
              selected>
              <!-- need to convert any times that don't exist in timeOptions -->
              {{ setting.value }}
            </option>
            <template :key="time" v-for="time in Object.keys(timeOptions)">
              <option :value="time">{{ timeOptions[time] }}</option>
            </template>
          </select>
        </div>
        <div v-if="setting.type === inputTypes.number" class="form-row">
          <label class="label" :for="setting.name">{{ setting.label }}</label>
          <select class="time" :id="setting.name" v-model="setting.value">
            <option
              v-if="!Object.keys(numberOptions).includes(setting.value.toString())"
              :value="setting.value"
              selected>
              <!-- converts num to string -->
              {{ setting.value.toString() }}
            </option>
            <template :key="num" v-for="num in Object.keys(numberOptions)">
              <option :value="num">{{ numberOptions[num] }}</option>
            </template>
          </select>
        </div>
      </div>
      <!-- MQTT -->
      <h2 id="storage">Timeout & Failures</h2>
      <div class="form-section" v-for="(setting, index) in config.mqtt" :key="index">
        <div v-if="setting.type === inputTypes.string" class="form-row">
          <label class="label" :for="setting.name">{{ setting.label }}</label>
          <input class="input" type="text" :id="setting.name" v-model="setting.value" />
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
  shaman: 'shaman', // custom obj
  mqtt: 'mqtt', // custom obj
  variables: 'variables', // custom obj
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
      value: '0h30m0s',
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
      type: inputTypes.shaman,
      name: 'shaman',
      value: [
        { type: inputTypes.boolean, name: 'enabled', label: 'Enable Shaman Storage', value: true }, // shamanSetting
        {
          type: inputTypes.garbageCollect,
          name: 'garbageCollect',
          label: 'Garbage Collect',
          value: [
            { type: inputTypes.time, name: 'period', label: 'Period', value: '24h0m0s' },
            { type: inputTypes.time, name: 'maxAge', label: 'Max Age', value: '24h0m0s' },
            {
              // TODO: confirm if input should be values separated by commas, or have a UI that makes a row for each item
              type: inputTypes.string,
              name: 'extraCheckoutPaths',
              label: 'Extra Checkout Paths',
              value: [],
            },
          ],
        },
      ],
    },
  ],
  timeoutFailures: [
    { type: inputTypes.time, name: 'task_timeout', label: 'Task Timeout', value: '' },
    { type: inputTypes.time, name: 'worker_timeout', label: 'Worker Timeout', value: '' },
    {
      type: inputTypes.number,
      name: 'blocklist_threshold',
      label: 'Blocklist Threshold',
      value: 3,
    },
    {
      type: inputTypes.number,
      name: 'task_fail_after_softfail_count',
      label: 'Task Fail after Soft Fail Count',
      value: 3,
    },
  ],
  // formatting back to .yaml will be a bit tricky for MQTT just bc of the nesting with mqtt and client
  mqtt: [
    { type: inputTypes.boolean, name: 'client', label: 'Enable MQTT Client', value: false }, // if broker || username || password
    { type: inputTypes.string, name: 'broker', label: 'Broker', value: '' },
    { type: inputTypes.string, name: 'clientID', label: 'Client ID', value: '' },
    { type: inputTypes.string, name: 'topic_prefix', label: 'Topic Prefix', value: '' },
    { type: inputTypes.string, name: 'username', label: 'Username', value: '' },
    { type: inputTypes.string, name: 'password', label: 'Password', value: '' },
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
    numberOptions,
  }),
  watch: {
    config: {
      handler(newValue, oldValue) {
        console.log(JSON.stringify(this.config.storage, null, 2));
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
