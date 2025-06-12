<template>
  <div class="global-yaml-config">
    <div class="nav">
      <div class="nav-container">
        <a href="#core-settings">Core Settings</a>
        <a href="#storage">Storage</a>
        <button class="save-button">Save</button>
      </div>
    </div>
    <form class="form-container" @submit="saveConfig">
      <h2 id="core-settings">Core Settings</h2>
      <div class="form-section" v-for="(setting, index) in core" :key="index">
        <label class="label" :for="'item-' + index">{{ setting.label }}</label>
        <input class="input" type="text" :id="'item-' + index" v-model="setting.value" />
      </div>
      <h2 id="storage">Storage</h2>
      <div class="form-section" v-for="(setting, index) in storage" :key="index">
        <label class="label" :for="'item-' + index">{{ setting.label }}</label>
        <input class="input" type="text" :id="'item-' + index" v-model="setting.value" />
      </div>
      <label class="switch">
        <input type="checkbox" />
        <span class="slider round"></span>
      </label>
    </form>
    <div>result: {{ JSON.stringify(core, null, 2) }}</div>
  </div>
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

export default {
  name: 'YamlConfigView',
  components: {
    NotificationBar,
    UpdateListener,
  },
  data: () => ({
    core: [
      { label: 'Name', value: '' },
      { label: 'Database', value: '' },
      { label: 'Database Check Period', value: '' },
      { label: 'Listening IP and Port Number', value: '' },
      { label: 'Auto Discoverable', value: false },
    ],
    storage: [
      { label: 'Local Manager Storage Path', value: '' },
      { label: 'Shared Storage Path', value: '' },
      { label: 'Enable Shaman Storage', value: false },
      {
        label: 'Garbage Collect',
        value: [
          { label: 'Period', value: '' },
          { label: 'Max Age', value: '' },
        ],
      },
      { label: 'Auto Discoverable', value: false },
    ],
    timeoutFailures: [
      { label: 'Task Timeout', value: '' },
      { label: 'Worker Timeout', value: '' },
      { label: 'Blocklist Threshold', value: '' },
      { label: 'Task Fail after Soft Fail Count', value: '' },
    ],
    mqtt: [
      { label: 'Broker', value: '' },
      { label: 'Client ID', value: '' },
      { label: 'Topic Prefix', value: '' },
      { label: 'Username', value: '' },
      { label: 'Password', value: '' },
    ],
    variables: [
      {
        label: 'Blender',
        value: [{ platform: '', path: '' }],
      },
      {
        label: 'Blender Args',
        value: [{ platform: '', path: '' }],
      },
    ],
  }),
  methods: {
    // SocketIO connection event handlers:
    onSIOReconnected() {},
    onSIODisconnected(reason) {},
  },
};
</script>

<style scoped>
#core-settings,
#storage {
  scroll-margin-top: 75px;
}
.save-button {
  background-color: var(--color-button-background);
  padding: 4px 8px;
  border-radius: 2px;
  margin-left: auto;
}
.nav {
  position: sticky;
  width: 100vw;
  top: 0;
  background-color: var(--color-background-column);
}
.nav-container {
  gap: 25px;
  align-items: center;
  justify-content: center;
  display: flex;
  flex-direction: row;
  padding: 10px 25px;
}
.global-yaml-config {
  align-items: center;
  justify-content: center;
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 25px;
  grid-column-end: col-3;
  grid-column-start: col-1;
  /* min-height: calc(
    100vh - calc(var(--header-height) - var(--footer-height) - calc(var(--grid-gap) * -12))
  ); */
  /* max-height: 100%; */
  /* max-width: 100vw; */
}

.form-container {
  width: 45%;
  display: flex;
  flex-direction: column;
  align-items: start;

  background-color: var(--color-background-column);
  border-radius: var(--border-radius);
  padding: 50px 75px;
}

.form-section {
  display: flex;
  align-items: start;
  flex-direction: column;
  gap: 8px;
  margin-bottom: 25px;
  width: 100%;
}

.input {
  flex: 1;
  margin-right: 10px;
  height: 30px;
  width: 75%;
}

.label {
  margin-bottom: 0px;
}

/* The switch - the box around the slider */
.switch {
  position: relative;
  display: inline-block;
  width: 60px;
  height: 34px;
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
  background-color: #ccc;
  -webkit-transition: 0.4s;
  transition: 0.4s;
}

.slider:before {
  position: absolute;
  content: '';
  height: 26px;
  width: 26px;
  left: 4px;
  bottom: 4px;
  background-color: white;
  -webkit-transition: 0.4s;
  transition: 0.4s;
}

input:checked + .slider {
  background-color: #2196f3;
}

input:focus + .slider {
  box-shadow: 0 0 1px #2196f3;
}

input:checked + .slider:before {
  -webkit-transform: translateX(26px);
  -ms-transform: translateX(26px);
  transform: translateX(26px);
}

/* Rounded sliders */
.slider.round {
  border-radius: 34px;
}

.slider.round:before {
  border-radius: 50%;
}
</style>
