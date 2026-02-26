<template>
  <router-view />
</template>

<script>
export default {
  name: 'App'
}
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

html, body, #app {
  height: 100%;
  background-color: #09090B;
}

.page-content {
  color: #FAFAFA;
}

.page-content h2 {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 16px;
}

.page-content p {
  color: #A1A1AA;
}
</style>
