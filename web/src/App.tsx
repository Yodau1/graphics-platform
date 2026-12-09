import { BrowserRouter, Route, Routes } from 'react-router'
import BackNavigation from './BackNavigation'
import Layout, { RequireSession } from './Layout'
import CatalogPage from './CatalogPage'
import RegisterPage from './RegisterPage'
import LoginPage from './LoginPage'
import MyResourcesPage from './MyResourcesPage'
import CreateResourcePage from './CreateResourcePage'
import ResourceDetailsPage from './ResourceDetailsPage'
import ModerationQueuePage from './ModerationQueuePage'
import PublishedResourcePage from './PublishedResourcePage'
import ResourceArchivePage from './ResourceArchivePage'
import AdminCategoriesPage from './AdminCategoriesPage'
import AdminUsersPage from './AdminUsersPage'
import AdminUserPage from './AdminUserPage'
import AdminCategoryEditPage from './AdminCategoryEditPage'
import AdminTagsPage from './AdminTagsPage'
import AdminStatisticsPage from './AdminStatisticsPage'
import AdminResourceHistoryPage from './AdminResourceHistoryPage'
import styles from './AccountPages.module.css'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route index element={<CatalogPage />} />
          <Route path="catalog/:id" element={<PublishedResourcePage />} />
          <Route path="register" element={<RegisterPage />} />
          <Route path="login" element={<LoginPage />} />

          <Route element={<RequireSession />}>
            <Route path="my-resources" element={<MyResourcesPage />} />
            <Route path="my-resources/favorites" element={<MyResourcesPage section="favorites" />} />
            <Route path="my-resources/downloads" element={<MyResourcesPage section="downloads" />} />
            <Route element={<RequireSession role="author" />}>
              <Route path="my-resources/list" element={<MyResourcesPage section="resources" />} />
              <Route path="my-resources/moderation" element={<MyResourcesPage section="moderation" />} />
              <Route path="my-resources/new" element={<CreateResourcePage />} />
            </Route>
            <Route path="my-resources/archive" element={<ResourceArchivePage />} />
            <Route path="my-resources/:id" element={<ResourceDetailsPage section="overview" />} />
            <Route path="my-resources/:id/files" element={<ResourceDetailsPage section="files" />} />
            <Route path="my-resources/:id/edit" element={<ResourceDetailsPage section="edit" />} />
            <Route path="my-resources/:id/review" element={<ResourceDetailsPage section="review" />} />
          </Route>

          <Route element={<RequireSession role="admin" />}>
            <Route path="moderation" element={<ModerationQueuePage />} />
            <Route path="moderation/:id" element={<ResourceDetailsPage moderation section="overview" />} />
            <Route path="moderation/:id/files" element={<ResourceDetailsPage moderation section="files" />} />
            <Route path="moderation/:id/review" element={<ResourceDetailsPage moderation section="review" />} />
            <Route path="moderation/:id/hide" element={<ResourceDetailsPage moderation section="hide" />} />
            <Route path="admin/tags" element={<AdminTagsPage />} />
            <Route path="admin/statistics" element={<AdminStatisticsPage />} />
            <Route path="admin/resources/:id/history" element={<AdminResourceHistoryPage />} />
            <Route path="admin/categories" element={<AdminCategoriesPage />} />
            <Route path="admin/users" element={<AdminUsersPage />} />
            <Route path="admin/users/:id" element={<AdminUserPage />} />
            <Route path="admin/categories/:id/edit" element={<AdminCategoryEditPage />} />
          </Route>

          <Route path="*" element={<main className={styles.page}><BackNavigation /><h1>Страница не найдена</h1></main>} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}
