<template>
  <div class="col col-workers-list">
    <h2 class="column-title">Tag Details</h2>

    <div class="action-buttons">
      <button @click="fetchTags">Refresh</button>
      <button @click="deleteTag" :disabled="tags.length === 0">
        Delete Tag
      </button>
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

    <!-- Table to display tags -->
    <table v-if="tags.length > 0" class="tag-table">
      <thead>
        <tr>
          <th>Name</th>
          <th>Description</th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="tag in tags"
          :key="tag.name"
          @click="onTagClick(tag)"
          :class="{ selected: isSelected(tag) }"
        >
          <td>{{ tag.name }}</td>
          <td>{{ tag.description }}</td>

          <!-- Name editing field -->
          <td>
            <input
              type="text"
              v-if="isSelected(tag)"
              v-model="tag.name"
              @blur="updateTagName(tag)"
            />
            <span v-else>{{ tag.name }}</span>
          </td>
        </tr>
      </tbody>
    </table>

    <div v-else class="dl-no-data">
      <span>No tags found.</span>
    </div>
  </div>
  <footer class="app-footer"></footer>
</template>

<style scoped>
.action-buttons {
  margin-bottom: 10px;
  margin-top: 10px;
}

.action-buttons button {
  margin-right: 10px;
}

/* Add some basic styling to the table */
.tag-table {
  background-color: var(--table-color-background-row-odd);
  border-radius: var(--border-radius);
  color: var(--color-text-muted);
  font-family: var(--font-family-mono);
  font-size: var(--font-size-sm);
  text-align: left;
  width: 100%;
  border-collapse: collapse;
  margin-top: 20px;
  overflow: hidden;
  position: relative;
  text-align: left;
  transform: translateZ(0);
}

.tag-table th {
  height: 24px;
  white-space: nowrap;
}

.tag-table td {
  border: 1px solid #ccc;
  padding: 8px;
  text-align: left;
}

.tag-table th {
  background-color: #f0f0f0;
}

.tag-table tbody tr:hover {
  background-color: #f5f5f5;
}

/* Style for selected row */
.tag-table tbody tr.selected {
  background-color: rgb(137, 130, 201);
  font-weight: bold;
}

.selected {
  background-color: #f0f0f0;
}
</style>

<script>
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
    };
  },

  mounted() {
    this.fetchTags();

    const api = new WorkerMgtApi(getAPIClient());
    window.api = api;
  },

  methods: {
    fetchTags() {
      this.workers
        .refreshTags()
        .then(() => {
          this.tags = this.workers.tags;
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
        .then(this.fetchTags)
        .catch((error) => {
          const errorMsg = JSON.stringify(error);
          useNotifs().add(`Error: ${errorMsg}`);
        });
    },

    deleteTag() {
      if (this.tags.length === 0) {
        return;
      }
      if (!this.selectedTag) {
        return;
      }
      // Find the index of the selected tag in the tags array
      const index = this.tags.findIndex(
        (tag) => tag.id === this.selectedTag.id
      );
      if (index !== -1) {
        const api = new WorkerMgtApi(getAPIClient());

        api
          .deleteWorkerTag(this.selectedTag.id)
          .then(() => {
            this.tags.splice(index, 1);
            this.selectedTag = null;
          })
          .catch((error) => {
            const errorMsg = JSON.stringify(error);
            useNotifs().add(`Error: ${errorMsg}`);
          });
      }
    },

    onTagClick(tag) {
      this.selectedTag = tag;
    },
  },

  computed: {
    isSelected() {
      return (tag) => tag === this.selectedTag;
    },
  },
};
</script>
