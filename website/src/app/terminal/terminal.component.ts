import { Component, Input } from '@angular/core';

@Component({
  standalone: false,
  selector: 'app-terminal',
  templateUrl: './terminal.component.html',
  styleUrls: ['./terminal.component.css']
})
export class TerminalComponent {
  @Input()
  text: any;
}
