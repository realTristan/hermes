import { Component } from '@angular/core';

import { GITHUB_URL } from '../constants';

@Component({
  standalone: false,
  selector: 'app-laptop',
  templateUrl: './laptop.component.html',
  styleUrls: ['./laptop.component.scss'],
})
export class LaptopComponent {
  readonly githubUrl = GITHUB_URL;
}
