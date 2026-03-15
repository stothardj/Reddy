import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { Activity } from '../models/activity';

// In production the Angular app is served by the same Go server, so we use a
// relative base URL.  During local `ng serve` we proxy to localhost:8080 via
// proxy.conf.json.
const API_BASE = '/api';

@Injectable({ providedIn: 'root' })
export class ActivityService {
  constructor(private http: HttpClient) {}

  list(search?: string, tag?: string): Observable<Activity[]> {
    let params = new HttpParams();
    if (search) params = params.set('search', search);
    if (tag)    params = params.set('tag', tag);
    return this.http.get<Activity[]>(`${API_BASE}/activities`, { params });
  }

  get(id: number): Observable<Activity> {
    return this.http.get<Activity>(`${API_BASE}/activities/${id}`);
  }

  triggerCollect(): Observable<{ status: string }> {
    return this.http.post<{ status: string }>(`${API_BASE}/collect`, {});
  }
}
