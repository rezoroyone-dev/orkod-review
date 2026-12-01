# ORKOD Route Manifest

## Source: `frontend/src/router.ts`

Total routes: 46 (45 named + 1 catch-all)

## Public Site Routes (26)

| # | Path | Name | Component | Chrome | Auth Required | Notes |
|---|------|------|-----------|--------|---------------|-------|
| 1 | /start | StartJourney | StartJourney.vue | none | No | Entry point |
| 2 | / | LanguageGate | LanguageGate.vue | none | No | Locale selector |
| 3 | /home | Home | HomePage.vue | public | No | Home page |
| 4 | /body | BodyExplorer | BodyExplorer3D.vue | public, stage | No | 3D body explorer |
| 5 | /organs/:region | OrganInfo | OrganInfoPage.vue | public | No | Organ detail |
| 6 | /symptoms | Symptoms | SymptomsPage.vue | public | No | Symptoms listing |
| 7 | /conditions | Conditions | ConditionsPage.vue | public | No | Conditions listing |
| 8 | /conditions/:categoryId/:organId/:conditionSlug | ConditionDetail | ConditionDetailPage.vue | public | No | Condition detail |
| 9 | /symptoms/:slug | SymptomDetail | SymptomDetailPage.vue | public | No | Symptom detail |
| 10 | /quiz | Quiz | QuizPage.vue | public | Yes | Questionnaire |
| 11 | /practitioners | practitioners | PractitionersPage.vue | public | No | Practitioner listing |
| 12 | /practitioners/:id | PractitionerDetail | PractitionerDetailPage.vue | public | No | Practitioner detail |
| 13 | /doctors | Doctors | DoctorsPage.vue | public | No | Doctor listing |
| 14 | /doctors/:id | DoctorDetail | DoctorDetailPage.vue | public | No | Doctor detail |
| 15 | /academy | Academy | AcademyPage.vue | public | No | Academy |
| 16 | /academy/:slug | AcademyCourse | AcademyCoursePage.vue | public | No | Course detail |
| 17 | /community | Community | CommunityPage.vue | public | No | Community |
| 18 | /consultations | Consultations | ConsultationsPage.vue | public | No | Consultations |
| 19 | /assistant | Assistant | AssistantPage.vue | public | No | AI assistant |
| 20 | /donations | Donations | DonationsPage.vue | public | No | Donations |
| 21 | /family | Family | FamilyPage.vue | public | No | Family |
| 22 | /book | BookShop | BookShopPage.vue | public | No | Book shop |
| 23 | /booking | Booking | BookingLandingPage.vue | public | Yes | Booking (auth) |
| 24 | /specialty/:slug | SpecialtyBooking | SpecialtyBookingPage.vue | public | Yes | Specialty booking |
| 25 | /contact | ContactUs | ContactUs.vue | public | No | Contact |
| 26 | /login | login | LogIn.vue | none | No | Login |
| 27 | /donate | (redirect) | → /donations | public | No | Redirect |

## Admin Routes (19)

| # | Path | Name | Component | Chrome | Permission |
|---|------|------|-----------|--------|------------|
| 28 | /admin/Dashboard | Dashboard | Dashboard.vue | admin | Any authenticated |
| 29 | /admin/Profile | Profile | Profile.vue | admin | Any authenticated |
| 30 | /admin/Scheduler | Scheduler | Scheduler.vue | admin | manage_schedules |
| 31 | /admin/People | People | People.vue | admin | Any authenticated |
| 32 | /admin/bill | bill | Bill.vue | admin | manage_schedules |
| 33 | /admin/healers | healers | Healers.vue | admin | manage_healers |
| 34 | /admin/sms | sms | Sms.vue | admin | Any authenticated |
| 35 | /admin/license | license | License.vue | admin | Any authenticated |
| 36 | /admin/ToolBar | ToolBar | ToolBar.vue | admin | Any authenticated |
| 37 | /admin/report | report | Report.vue | admin | view_reports |
| 38 | /admin/Meditations | Meditations | Meditations.vue | admin | manage_meditations |
| 39 | /admin/Center | Center | Center.vue | admin | manage_centers |
| 40 | /admin/ToolBox | ToolBox | ToolBox.vue | admin | Any authenticated |
| 41 | /admin/Help | Help | Help.vue | admin | Any authenticated |
| 42 | /admin/Roles | Roles | RoleManagement.vue | admin | manage_roles |
| 43 | /admin/Users | Users | UserManagement.vue | admin | manage_users |
| 44 | /admin/Availability | Availability | HealerAvailability.vue | admin | set_availability |
| 45 | /admin/Inbox | Inbox | Inbox.vue | admin | manage_inbox |
| 46 | /admin/AuditLogs | AuditLogs | AuditLogs.vue | admin | view_audit_logs |

## Catch-All (1)

| # | Path | Name | Component | Chrome |
|---|------|------|-----------|--------|
| 47 | /:pathMatch(.*)* | NotFound | NotFound.vue | none |

## Locales Supported
- en (English)
- fr (French)
- ar (Arabic - RTL)
- id (Indonesian)

## Themes Supported
- Light
- Dark
- Purple

## Viewports for Visual Testing
- 360 × 800 (Mobile small)
- 390 × 844 (Mobile iPhone 12/13/14)
- 414 × 896 (Mobile iPhone Plus/Max)
- 768 × 1024 (Tablet portrait)
- 1024 × 768 (Tablet landscape)
- 1440 × 900 (Desktop laptop)
- 1920 × 1080 (Desktop Full HD)

## Notes
- Dynamic routes (`:region`, `:categoryId`, `:organId`, `:conditionSlug`, `:id`, `:slug`) require valid parameters to render
- Admin routes require authentication
- Quiz, Booking, SpecialtyBooking require authentication
- 3D Body Explorer uses WebGL (stage mode)
- Arabic (ar) locale uses RTL layout; 3D body, photographs, and book covers are NOT mirrored
