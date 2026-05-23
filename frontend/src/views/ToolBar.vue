<template>
  <div>
    <v-app-bar dark color="indigo" app>
      <v-app-bar-nav-icon @click.stop="drawer = !drawer"></v-app-bar-nav-icon>
      <v-toolbar-title class="white--text">Clinic</v-toolbar-title>
      <v-spacer></v-spacer>
      <div class="hidden-sm-and-down">
        <v-btn variant="text">About</v-btn>
        <v-btn variant="text">Contacts</v-btn>
        <router-link to="/LogIn">
          <v-btn variant="text">Login</v-btn>
        </router-link>
      </div>
    </v-app-bar>
    <v-navigation-drawer app clipped permanent fixed v-model="drawer">
      <v-list>
        <v-list-item>
          <template v-slot:prepend>
            <v-icon>mdi-home</v-icon>
          </template>
          <v-list-item-title>Home</v-list-item-title>
        </v-list-item>

        <v-list-group value="Users">
          <template v-slot:activator="{ props }">
            <v-list-item v-bind="props" prepend-icon="mdi-account-circle" title="Users"></v-list-item>
          </template>

          <v-list-group value="Admin" sub-group>
            <template v-slot:activator="{ props }">
              <v-list-item v-bind="props" title="Admin"></v-list-item>
            </template>

            <v-list-item v-for="(admin, i) in admins" :key="i">
              <v-list-item-title>{{ admin[0] }}</v-list-item-title>
              <template v-slot:append>
                <v-icon>{{ admin[1] }}</v-icon>
              </template>
            </v-list-item>
          </v-list-group>

          <v-list-group sub-group value="Actions">
            <template v-slot:activator="{ props }">
              <v-list-item v-bind="props" title="Actions"></v-list-item>
            </template>

            <v-list-item v-for="(crud, i) in cruds" :key="i">
              <v-list-item-title>{{ crud[0] }}</v-list-item-title>
              <template v-slot:append>
                <v-icon>{{ crud[1] }}</v-icon>
              </template>
            </v-list-item>
          </v-list-group>
        </v-list-group>
      </v-list>
    </v-navigation-drawer>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';

const drawer = ref(true);
const admins = ref([
  ['Management', 'mdi-people-outline'],
  ['Settings', 'mdi-cog']
]);
const cruds = ref([
  ['Create', 'mdi-plus'],
  ['Read', 'mdi-file-document-outline'],
  ['Update', 'mdi-update'],
  ['Delete', 'mdi-delete']
]);
</script>
