import { defineStore } from 'pinia';

import * as API from '@/manager-api';
import { getAPIClient } from '@/api-client';
import { useJobs } from '@/stores/jobs';

const jobsAPI = new API.JobsApi(getAPIClient());

// 'use' prefix is idiomatic for Pinia stores.
// See https://pinia.vuejs.org/core-concepts/
export const useTasks = defineStore('tasks', {
  state: () => ({
    /** @type {API.Task} */
    activeTask: null,
    /**
     * ID of the active task. Easier to query than `activeTask ? activeTask.id : ""`.
     * @type {string}
     */
    activeTaskID: '',
    selectedTasks: [],
  }),
  getters: {
    canCancel() {
      const jobs = useJobs();
      const activeJob = jobs.activeJob;

      if (!activeJob) {
        console.warn('no active job, unable to determine whether the task(s) is cancellable');
        return false;
      }

      if (activeJob.status == 'pause-requested') {
        // Cancelling task(s) should not be possible while the job is being paused.
        // In the future this might be supported, see issue #104315.
        return false;
      }
      // Allow cancellation for specified task statuses.
      return this._anyTaskWithStatus(['queued', 'active', 'soft-failed']);
    },
    canRequeue() {
      return this._anyTaskWithStatus(['canceled', 'completed', 'failed']);
    },
  },
  actions: {
    setSelectedTasks(tasks) {
      this.$patch({
        selectedTasks: tasks,
      });
    },
    clearSelectedTasks() {
      this.$patch({
        selectedTasks: [],
      });
    },
    setActiveTaskID(taskID) {
      this.$patch({
        activeTask: { id: taskID },
        activeTaskID: taskID,
      });
    },
    setActiveTask(task) {
      this.$patch({
        activeTask: task,
        activeTaskID: task.id,
      });
    },
    clearActiveTask() {
      this.$patch({
        activeTask: null,
        activeTaskID: '',
      });
    },

    /**
     * Actions on the selected tasks.
     *
     * All the action functions return a promise that resolves when the action has been performed.
     *
     * TODO: actually have these work on all selected tasks. For simplicity, the
     * code now assumes that only the active task needs to be operated on.
     */
    cancelTasks() {
      return this._setTaskStatus('canceled');
    },
    requeueTasks() {
      return this._setTaskStatus('queued');
    },

    // Internal methods.

    /**
     *
     * @param {string[]} statuses
     * @returns bool indicating whether there is a selected task with any of the given statuses.
     */
    _anyTaskWithStatus(statuses) {
      if (this.selectedTasks && this.selectedTasks.length > 0) {
        return this.selectedTasks.some((task) => statuses.includes(task.status));
      }
      return false;
    },

    /**
     * Transition the selected task(s) to the new status.
     * @param {string} newStatus
     * @returns a Promise for the API request.
     */
    _setTaskStatus(newStatus) {
      if (!this.selectedTasks.length > 0) {
        console.warn(`_setTaskStatus(${newStatus}) impossible, no selected tasks`);
        return;
      }
      const statuschange = new API.TaskStatusChange(newStatus, 'requested from web interface');
      return Promise.all(
        this.selectedTasks.map((task) => {
          return jobsAPI.setTaskStatus(task.id, statuschange);
        })
      );
    },
  },
});
