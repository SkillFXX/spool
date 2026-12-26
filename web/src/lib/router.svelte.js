// Routeur minimal basé sur le hash de l'URL : #/home, #/search/<texte>, #/playlist/<id>, #/chart/<id>, #/liked
export const route = $state({ page: 'home', a: '' });

function read() {
  const [, page = 'home', arg = ''] = location.hash.split('/');
  route.page = page;
  route.a = decodeURIComponent(arg);
}
addEventListener('hashchange', read);
read();

export const go = (hash) => (location.hash = hash);
