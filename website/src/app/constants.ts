export interface NavbarLink {
  text: string;
  href: string;
}

export const GITHUB_URL = 'https://github.com/realTristan/hermes';

export const README_URL = `${GITHUB_URL}#readme`;

export const CLOUD_README_URL = `${GITHUB_URL}#hermes-cloud`;

export const INSTALL_COMMAND = 'go get -u github.com/realTristan/hermes';

export const SERVE_COMMAND = 'go run ./cloud/app/server serve -p 3000';

export const NAVBAR_LINKS: NavbarLink[] = [
  { text: 'Documentation', href: README_URL },
  { text: 'Install', href: '#install' },
  { text: 'Cloud', href: '#cloud' },
  { text: 'GitHub', href: '#github' },
];
