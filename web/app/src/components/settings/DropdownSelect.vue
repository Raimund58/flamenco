<style scoped>
select {
  height: var(--input-height);
}
</style>

<script>
export default {
  props: ['modelValue', 'id', 'disabled', 'options', 'required', 'strict'],
  emits: ['update:modelValue'],
  created() {
    // On init, if strict is enabled, and the value is a non-option, print the error message
    if (
      this.strict &&
      !(this.modelValue in this.options) &&
      this.modelValue !== '' &&
      this.modelValue !== null &&
      this.modelValue !== undefined
    ) {
      this.errorMsg = 'Invalid option.';
    }
  },
  methods: {
    onChange(event) {
      // Update the value from the parent component
      this.$emit('update:modelValue', event.target.value);
    },
  },
};
</script>

<template>
  <select
    :required="required"
    :id="id"
    :value="modelValue"
    @change="$emit('update:modelValue', $event.target.value)"
    :disabled="disabled">
    <!-- The default to show and select if modelValue is a non-option and either an empty string, null, or undefined -->
    <option
      :value="''"
      :selected="
        !(modelValue in options) &&
        (modelValue === '' || modelValue === null || modelValue === undefined)
      ">
      {{ 'Select an option' }}
    </option>
    <!-- Show the non-option value if it is not an empty string, null, or undefined; disable it if strict is enabled -->
    <option
      v-if="
        !(modelValue in options) &&
        modelValue !== '' &&
        modelValue !== null &&
        modelValue !== undefined
      "
      :disabled="!(modelValue in options) && strict"
      :value="modelValue"
      :selected="!(modelValue in options) && !strict">
      {{ modelValue }}
    </option>
    <template :key="o" v-for="o in Object.keys(options)">
      <option :value="o">{{ options[o] }}</option>
    </template>
  </select>
</template>
