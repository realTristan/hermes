import { Component } from '@angular/core';

import { CLOUD_README_URL, GITHUB_URL, INSTALL_COMMAND, SERVE_COMMAND } from './constants';

@Component({
  standalone: false,
  selector: 'app-root',
  templateUrl: './app.component.html',
  styleUrls: ['./app.component.css'],
})
export class AppComponent {
  readonly title = 'hermescloud';

  readonly githubUrl = GITHUB_URL;

  readonly cloudReadmeUrl = CLOUD_README_URL;

  readonly installCommand = INSTALL_COMMAND;

  readonly serveCommand = SERVE_COMMAND;
}
