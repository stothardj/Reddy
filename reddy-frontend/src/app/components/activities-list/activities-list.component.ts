import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterModule } from '@angular/router';
import { FormsModule } from '@angular/forms';
import { ActivityService } from '../../services/activity.service';
import { Activity } from '../../models/activity';

@Component({
  selector: 'app-activities-list',
  standalone: true,
  imports: [CommonModule, RouterModule, FormsModule],
  templateUrl: './activities-list.component.html',
  styleUrls: ['./activities-list.component.css'],
})
export class ActivitiesListComponent implements OnInit {
  activities: Activity[] = [];
  loading = false;
  error = '';
  search = '';
  selectedTag = '';
  collectStatus = '';
  collectLoading = false;

  readonly allTags = [
    'museum', 'park', 'playground', 'library', 'class',
    'swimming', 'art', 'music', 'dance', 'storytime',
    'outdoors', 'farm', 'animals', 'toddler', 'baby', 'family',
  ];

  constructor(private svc: ActivityService) {}

  ngOnInit() {
    this.load();
  }

  load() {
    this.loading = true;
    this.error = '';
    this.svc.list(this.search || undefined, this.selectedTag || undefined).subscribe({
      next: (data) => {
        this.activities = data;
        this.loading = false;
      },
      error: (err) => {
        this.error = 'Failed to load activities. Is the server running?';
        this.loading = false;
        console.error(err);
      },
    });
  }

  onSearch() {
    this.load();
  }

  selectTag(tag: string) {
    this.selectedTag = this.selectedTag === tag ? '' : tag;
    this.load();
  }

  collect() {
    this.collectLoading = true;
    this.collectStatus = '';
    this.svc.triggerCollect().subscribe({
      next: (res) => {
        this.collectStatus = res.status;
        this.collectLoading = false;
        setTimeout(() => this.load(), 3000);
      },
      error: () => {
        this.collectStatus = 'Collection failed.';
        this.collectLoading = false;
      },
    });
  }

  ageRange(a: Activity): string {
    if (a.age_min === 0 && a.age_max === 0) return 'All ages';
    if (a.age_max === 0) return `${a.age_min}+ years`;
    return `${a.age_min}–${a.age_max} years`;
  }

  formatDate(iso: string): string {
    return new Date(iso).toLocaleDateString('en-US', {
      month: 'short', day: 'numeric', year: 'numeric',
    });
  }
}
