import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ActivatedRoute, RouterModule } from '@angular/router';
import { ActivityService } from '../../services/activity.service';
import { Activity } from '../../models/activity';

@Component({
  selector: 'app-activity-detail',
  standalone: true,
  imports: [CommonModule, RouterModule],
  templateUrl: './activity-detail.component.html',
  styleUrls: ['./activity-detail.component.css'],
})
export class ActivityDetailComponent implements OnInit {
  activity: Activity | null = null;
  loading = false;
  error = '';

  constructor(private route: ActivatedRoute, private svc: ActivityService) {}

  ngOnInit() {
    const id = Number(this.route.snapshot.paramMap.get('id'));
    this.loading = true;
    this.svc.get(id).subscribe({
      next: (a) => { this.activity = a; this.loading = false; },
      error: () => { this.error = 'Activity not found.'; this.loading = false; },
    });
  }

  ageRange(a: Activity): string {
    if (a.age_min === 0 && a.age_max === 0) return 'All ages';
    if (a.age_max === 0) return `${a.age_min}+ years`;
    return `${a.age_min}–${a.age_max} years`;
  }

  formatDate(iso: string): string {
    return new Date(iso).toLocaleDateString('en-US', {
      month: 'long', day: 'numeric', year: 'numeric',
    });
  }
}
