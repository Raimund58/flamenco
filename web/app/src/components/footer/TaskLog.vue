<script setup>
import { onMounted, onUnmounted } from 'vue';
import { TabulatorFull as Tabulator } from 'tabulator-tables';
import { useTaskLog } from '@/stores/tasklog';
import { useTasks } from '@/stores/tasks';
import { getAPIClient } from '@/api-client';
import { JobsApi } from '@/manager-api';

const taskLog = useTaskLog();
const tasks = useTasks();

const props = defineProps({
  isFooter: {
    type: Boolean,
    reqired: false,
    default: true,
  },
  uniqueId: {
    type: String,
    reqired: false,
    default: 'task_log_list',
  },
});

let tabulator = null;

const tabOptions = {
  columns: [
    {
      title: 'Log Lines',
      field: 'line',
      sorter: 'string',
      widthGrow: 1,
      resizable: false,
      formatter: "textarea",
    },  
  ],
  headerVisible: false,
  layout: 'fitDataStretch',
  resizableColumnFit: true,
  height: props.isFooter ? 'calc(25vh - 3rem)' : 'calc (100vh - 3rem)', // Must be set in order for the virtual DOM to function correctly.
  data: taskLog.history,
  placeholder: 'Task log will appear here',
  selectable: false,
};

onMounted(() => {
  tabulator = new Tabulator('#' + props.uniqueId, tabOptions);

  tabulator.on('tableBuilt', _scrollToBottom);
  tabulator.on('tableBuilt', _subscribeToPinia);

  _fetchLogTail(tasks.activeTaskID);
});

onUnmounted(() => {
  // taskLog.clear(); // Disables becouse it would celar log for currently selected task in TaskDetail.vue
});

tasks.$subscribe((_, state) => {
  _fetchLogTail(state.activeTaskID);
});

function _scrollToBottom() {
  if (taskLog.empty) return;
  tabulator.scrollToRow(taskLog.lastID, 'bottom', false);
}

function _subscribeToPinia() {
  taskLog.$subscribe(() => {
    tabulator.setData(taskLog.history).then(_scrollToBottom);
  });
}

function _fetchLogTail(taskID) {
  taskLog.clear();

  if (!taskID) return;

  const jobsAPI = new JobsApi(getAPIClient());
  return jobsAPI.fetchTaskLogTail(taskID).then((logTail) => {
    taskLog.addChunk(logTail);
  });
}
</script>

<template>
  <div :id="uniqueId"></div>
</template>
