<style scoped>
select {
  height: 35px;
}
</style>

<script>
export default {
  props: ['modelValue', 'id', 'disabled', 'options'],
  emits: ['update:modelValue'],
};
</script>

<template>
  <select
    class="time"
    :id="id"
    :value="modelValue"
    @change="$emit('update:modelValue', $event.target.value)"
    :disabled="disabled">
    <!-- 
    This option only shows if its current value does not match any of the preset options.
    NOTE: Casting modelValue to string is necessary for the v-if check because
     Object.keys() casts key values to strings 
     (i.e. it won't work properly for keys of number type) -->
    <option
      v-if="!Object.keys(options).includes(modelValue.toString())"
      :value="modelValue"
      selected>
      <!-- TODO: convert any times that don't exist in timeOptions -->
      {{ modelValue.toString() }}
    </option>
    <template :key="o" v-for="o in Object.keys(options)">
      <option :value="o">{{ options[o] }}</option>
    </template>
  </select>
</template>
