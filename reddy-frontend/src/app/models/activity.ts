export interface Activity {
  id: number;
  title: string;
  description: string;
  source_url: string;
  image_url?: string;
  location: string;
  age_min: number;
  age_max: number;
  tags: string[];
  collected_at: string;
}
