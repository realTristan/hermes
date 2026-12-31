import { Component } from '@angular/core';

import { NAVBAR_LINKS } from '../constants';

@Component({
  standalone: false,
  selector: 'app-navbar',
  templateUrl: './navbar.component.html',
})
export class NavbarComponent {
  readonly links = NAVBAR_LINKS;
}
