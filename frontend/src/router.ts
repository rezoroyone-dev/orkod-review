import { createRouter, createWebHistory, RouteRecordRaw } from 'vue-router';
import LogIn from "@/components/LogIn.vue";
import { useUserStore } from '@/stores/user';

// Route permission requirements map
const routePermissions: Record<string, string | string[] | undefined> = {
  'Dashboard': undefined,           // Any authenticated user
  'Profile': undefined,             // Any authenticated user
  'Scheduler': 'manage_schedules',  // Requires manage_schedules permission
  'People': undefined,              // Any authenticated user (view people)
  'bill': 'manage_schedules',       // Requires manage_schedules permission
  'healers': 'manage_healers',      // Requires manage_healers permission
  'sms': undefined,                 // Any authenticated user
  'license': undefined,             // Any authenticated user
  'ToolBar': undefined,             // Any authenticated user
  'report': 'view_reports',         // Requires view_reports permission
  'Meditations': 'manage_meditations', // Requires manage_meditations permission
  'Center': 'manage_centers',       // Requires manage_centers permission
  'ToolBox': undefined,             // Any authenticated user
  'Help': undefined,                // Any authenticated user
  'Roles': 'manage_roles',          // Requires manage_roles permission
  'Users': 'manage_users',          // Requires manage_users permission
  'Availability': 'set_availability', // Requires set_availability permission
  'Inbox': 'manage_inbox',          // Requires manage_inbox permission
  'AuditLogs': 'view_audit_logs',   // Requires view_audit_logs permission
};

const routes: Array<RouteRecordRaw> = [
  {
    path: '/',
    name: 'Home',
    component: () => import('@/views/LandingPage.vue'),
  },
  {
    path: '/login',
    name: 'login',
    component: LogIn,
  },
  {
    path: '/booking',
    name: 'booking',
    component: () => import('@/components/PublicBooking.vue')
  },
  {
    path: '/contact',
    name: 'ContactUs',
    component: () => import('@/views/ContactUs.vue')
  },
  {
    path: '/admin/Dashboard',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue')
  },
  {
    path: '/admin/Profile',
    name: 'Profile',
    component: () => import('@/components/Profile.vue')
  },
  {
    path: '/admin/Scheduler',
    name: 'Scheduler',
    component: () => import('@/components/scheduler/Scheduler.vue')
  },
  {
    path: '/admin/People',
    name: 'People',
    component: () => import('@/components/people/People.vue')
  },
  {
    path: '/admin/bill',
    name: 'bill',
    component: () => import('@/components/Bill.vue')
  },
  {
    path: '/admin/healers',
    name: 'healers',
    component: () => import('@/components/healers/Healers.vue')
  },
  {
    path: '/admin/sms',
    name: 'sms',
    component: () => import('@/components/Sms.vue')
  },
  {
    path: '/admin/license',
    name: 'license',
    component: () => import('@/components/License.vue')
  },
  {
    path: '/admin/ToolBar',
    name: 'ToolBar',
    component: () => import('@/views/ToolBar.vue')
  },
  {
    path: '/admin/report',
    name: 'report',
    component: () => import('@/components/reporting/Report.vue')
  },
  {
    path: '/admin/Meditations',
    name: 'Meditations',
    component: () => import('@/components/Meditations.vue')
  },
  {
    path: '/admin/Center',
    name: 'Center',
    component: () => import('@/components/Center.vue')
  },
  {
    path: '/admin/ToolBox',
    name: 'ToolBox',
    component: () => import('@/components/ToolBox.vue')
  },
  {
    path: '/admin/Help',
    name: 'Help',
    component: () => import('@/components/Help.vue')
  },
  {
    path: '/admin/Roles',
    name: 'Roles',
    component: () => import('@/components/RoleManagement.vue')
  },
  {
    path: '/admin/Users',
    name: 'Users',
    component: () => import('@/components/UserManagement.vue')
  },
  {
    path: '/admin/Availability',
    name: 'Availability',
    component: () => import('@/components/healers/HealerAvailability.vue')
  },
  {
    path: '/admin/Inbox',
    name: 'Inbox',
    component: () => import('@/components/Inbox.vue')
  },
  {
    path: '/admin/AuditLogs',
    name: 'AuditLogs',
    component: () => import('@/components/AuditLogs.vue')
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/NotFound.vue')
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

router.beforeEach((to, from, next) => {
  const userStore = useUserStore();
  const isAdminRoute = to.path.startsWith('/admin');
  const isAuthenticated = userStore.isAuthenticated;

  // Allow access to login page always
  if (to.path === '/login') {
    next();
    return;
  }

  // Redirect to login if not authenticated for admin routes
  // BUT allow the login page to handle 2FA flow
  if (isAdminRoute && !isAuthenticated) {
    // Check if we're coming from a 2FA verification attempt
    // If so, let the login page handle it instead of redirecting
    if (from.path === '/login') {
      // We're already on the login flow, let it handle 2FA
      next();
      return;
    }
    next('/login');
    return;
  }

  // Check route-specific permissions
  const routeName = to.name as string;
  const requiredPermission = routePermissions[routeName];
  
  if (requiredPermission && isAuthenticated) {
    // Handle single permission or array of permissions
    const hasAccess = Array.isArray(requiredPermission)
      ? userStore.hasAnyPermission(requiredPermission)
      : userStore.hasPermission(requiredPermission);
    
    if (!hasAccess) {
      // User lacks required permission - redirect to dashboard with error
      console.warn(`Access denied: Missing permission "${requiredPermission}" for route "${routeName}"`);
      next('/admin/Dashboard');
      return;
    }
  }

  next();
});

export default router;
