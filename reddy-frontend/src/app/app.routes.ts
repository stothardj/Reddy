import { Routes } from '@angular/router';
import { ActivitiesListComponent } from './components/activities-list/activities-list.component';
import { ActivityDetailComponent } from './components/activity-detail/activity-detail.component';

export const routes: Routes = [
  { path: '', component: ActivitiesListComponent },
  { path: 'activities/:id', component: ActivityDetailComponent },
  { path: '**', redirectTo: '' },
];
