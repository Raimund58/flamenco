<template>
  <div class="global-yaml-config col">Hello!!!</div>

  <footer class="app-footer"><notification-bar /></footer>

  <!-- TODO: add main subscription -->
  <update-listener
    ref="updateListener"
    mainSubscription=""
    @sioReconnected="onSIOReconnected"
    @sioDisconnected="onSIODisconnected" />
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
  data: () => ({}),
  methods: {
    // SocketIO connection event handlers:
    onSIOReconnected() {},
    onSIODisconnected(reason) {},
  },
};
</script>

<style scoped>
.global-yaml-config {
  align-items: center;
  display: flex;
  grid-column-end: col-3;
  grid-column-start: col-1;
  justify-content: center;
  height: calc(
    100vh - calc(var(--header-height) - var(--footer-height) - calc(var(--grid-gap) * -12))
  );
  max-height: 100%;
  max-width: 100%;
}
</style>
