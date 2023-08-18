<template>
  <div class="col col-workers-list">
    <h2 class="column-title">Tag Details</h2>

    <div class="action-buttons btn-bar-group">
      <div class="btn-bar">
        <button @click="fetchTags">Refresh</button>
        <button @click="deleteTag" :disabled="!selectedTag">Delete Tag</button>
      </div>
    </div>

    <div class="action-buttons">
      <form @submit="createTag">
        <input
          type="text"
          name="newtagname"
          v-model="newTagName"
          placeholder="New Tag Name"
        />
        <button type="submit">Create Tag</button>
      </form>
    </div>

    <div id="tag-table-container"></div>
  </div>
  <footer class="app-footer"></footer>
</template>

<style scoped>
@import "@/assets/base.css";
</style>

<script>
import { TabulatorFull as Tabulator } from "tabulator-tables";
import { useWorkers } from "@/stores/workers";
import { useNotifs } from "@/stores/notifications";
import { WorkerMgtApi } from "@/manager-api";
import { WorkerTag } from "@/manager-api";
import { getAPIClient } from "@/api-client";
import TabItem from "@/components/TabItem.vue";
import TabsWrapper from "@/components/TabsWrapper.vue";

export default {
  components: {
    TabItem,
    TabsWrapper,
  },
  data() {
    return {
      tags: [],
      selectedTag: null,
      newTagName: "",
      workers: useWorkers(),
      activeRowIndex: -1,
    };
  },

  mounted() {
    this.fetchTags();

    const vueComponent = this;
    const api = new WorkerMgtApi(getAPIClient());
    window.api = api;

    const tag_options = {
      columns: [
        { title: "Name", field: "name", sorter: "string" },
        { title: "Description", field: "description", sorter: "string" },
      ],
      rowFormatter(row) {
        const data = row.getData();
        const isActive = data.id === vueComponent.activeTagID;
        const classList = row.getElement().classList;
        classList.toggle("active-row", isActive);
        classList.toggle("deletion-requested", !!data.delete_requested_at);
      },
      layout: "fitData",
      layoutColumnsOnNewData: true,
      height: "525px", // Must be set in order for the virtual DOM to function correctly.
      selectable: true, // The active worker is tracked by click events, not row selection.
    };

    this.tabulator = new Tabulator("#tag-table-container", tag_options);
    this.tabulator.on("rowClick", this.onRowClick);
    this.tabulator.on("tableBuilt", () => {
      this.fetchTags();
    });
  },

  methods: {
    sortData() {
      const tab = this.tabulator;
      tab.setSort(tab.getSorters()); // This triggers re-sorting.
    },
    _onTableBuilt() {
      this.fetchTags();
    },
    fetchTags() {
      this.workers
        .refreshTags()
        .then(() => {
          this.tags = this.workers.tags;
          this.tabulator.setData(this.tags);
        })
        .catch((error) => {
          const errorMsg = JSON.stringify(error);
          useNotifs().add(`Error: ${errorMsg}`);
        });
    },

    createTag(event) {
      event.preventDefault();

      const api = new WorkerMgtApi(getAPIClient());
      const newTag = new WorkerTag(this.newTagName);

      api
        .createWorkerTag(newTag)
        .then(() => {
          this.fetchTags(); // Refresh table data
        })
        .catch((error) => {
          const errorMsg = JSON.stringify(error);
          useNotifs().add(`Error: ${errorMsg}`);
        });
    },

    deleteTag() {
      if (!this.selectedTag) {
        return;
      }

      const api = new WorkerMgtApi(getAPIClient());
      api
        .deleteWorkerTag(this.selectedTag.id)
        .then(() => {
          const index = this.tags.findIndex(
            (tag) => tag.id === this.selectedTag.id
          );
          if (index !== -1) {
            this.tags.splice(index, 1);
          }

          this.selectedTag = null;
          this.tabulator.setData(this.tags);
        })
        .catch((error) => {
          const errorMsg = JSON.stringify(error);
          useNotifs().add(`Error: ${errorMsg}`);
        });
    },

    onRowClick(event, row) {
      const tag = row.getData();
      this.onTagClick(tag, row.getIndex());
    },

    onTagClick(tag, rowIndex) {
      console.log("Clicked Tag:", tag);
      console.log("Selected Tag:", this.selectedTag);
      this.selectedTag = this.selectedTag === tag ? null : tag;
      this.activeRowIndex = rowIndex;
    },
  },

  computed: {
    isSelected() {
      return (tag) => tag === this.selectedTag;
    },
  },
};
</script>
