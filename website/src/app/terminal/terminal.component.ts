import { Component, Input } from '@angular/core';

@Component({
  standalone: false,
  selector: 'app-terminal',
  templateUrl: './terminal.component.html',
})
export class TerminalComponent {
  @Input()
  text = '';
}
