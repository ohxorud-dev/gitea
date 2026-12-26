import {initDropdown} from '../modules/dropdown.ts';
import {createElementFromHTML, queryElems, toggleElem} from '../utils/dom.ts';
import {html, htmlRaw} from '../utils/html.ts';
import {svg} from '../svg.ts';

type RepoItem = {full_name: string; html_url: string; private: boolean; fork: boolean};
type RepoSearchResponse = {data: Array<{repository: RepoItem}>};

function repoIcon(repo: RepoItem): string {
  if (repo.private) return svg('octicon-lock', 16);
  if (repo.fork) return svg('octicon-repo-forked', 16);
  return svg('octicon-repo', 16);
}

// quick repo switcher: the caret next to the repo name opens a remote-search dropdown
// listing the owner's repositories, and navigates to the selected one
// with "data-filter-url", it filters the current page by the selected repository instead of opening it
export function initRepoSwitcher(el: HTMLElement) {
  const currentFullName = el.getAttribute('data-current-full-name')!.toLowerCase();
  const filterUrl = el.getAttribute('data-filter-url');
  const dropdown = initDropdown(el, {
    onMenuUpdated: () => queryElems(el, '.item-all', (item) => toggleElem(item, !dropdown.search!.value.trim())), // "Enter" picks the first match
    remote: {
      url: el.getAttribute('data-query-url')!,
      items: (data: RepoSearchResponse) => data.data.map(({repository: repo}) => {
        const svgCheck = repo.full_name.toLowerCase() === currentFullName ? svg('octicon-check', 16) : '';
        const svgRepoIcon = repoIcon(repo);
        const href = filterUrl ? filterUrl.replace('{repo}', () => encodeURIComponent(repo.full_name)) : repo.html_url;
        return createElementFromHTML(html`
          <a class="item" href="${href}">
            <span class="tw-w-[16px]">${htmlRaw(svgCheck)}</span>
            <span>${htmlRaw(svgRepoIcon)}</span>
            <span class="gt-ellipsis">${filterUrl ? repo.full_name : repo.full_name.split('/')[1]}</span>
          </a>
        `);
      }),
    },
  });
}
