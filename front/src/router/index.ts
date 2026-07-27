import { createRouter, createWebHistory } from "vue-router";
import Detail from "../views/Detail.vue";
import Home from "../views/Home.vue";
import RAG from "../views/RAG.vue";

const routes = [
  { path: "/", component: Home },
  { path: "/detail/:assistantId", component: Detail },
  { path: "/rag/:assistantId", component: RAG },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

export default router;
