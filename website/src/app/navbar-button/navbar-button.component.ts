import { Component, Input } from '@angular/core';

@Component({
  standalone: false,
  selector: 'app-navbar-button',
  templateUrl: './navbar-button.component.html',
})
export class NavbarButtonComponent {
  @Input()
  text = '';

  @Input()
  href = '';
}
