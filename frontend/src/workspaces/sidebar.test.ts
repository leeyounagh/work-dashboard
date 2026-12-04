// @vitest-environment happy-dom
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workspace } from '../lib/widgets';
import { renderSidebar, type SidebarHandlers, type SidebarState } from './sidebar';

const ws = (id: string, name = id): Workspace => ({ id, name, folders: [], widgets: [] }) as Workspace;

let listHost: HTMLElement;
let editorHost: HTMLElement;
let handlers: SidebarHandlers;

function state(extra: Partial<SidebarState> = {}): SidebarState {
  return { workspaces: [ws('a', '알파'), ws('b', '베타')], problems: [], selectedId: null, draft: null, dirty: false, saving: false, ...extra };
}

beforeEach(() => {
  listHost = document.createElement('div');
  editorHost = document.createElement('div');
  handlers = {
    select: vi.fn(), create: vi.fn(), rename: vi.fn(), editNotes: vi.fn(), editTopics: vi.fn(),
    addFolder: vi.fn(), removeFolder: vi.fn(), save: vi.fn(), remove: vi.fn(),
    reorderWorkspaces: vi.fn(), reorderFolders: vi.fn(),
  };
});

describe('workspace list delete button', () => {
  it('shows a delete button on every workspace row', () => {
    renderSidebar(listHost, editorHost, state(), handlers, true);
    const buttons = listHost.querySelectorAll<HTMLButtonElement>('li.ws-row .ws-delete');
    expect(buttons).toHaveLength(2);
    expect(buttons[0].getAttribute('aria-label')).toBe('알파 워크스페이스 삭제');
  });

  it('removes that workspace without selecting it', () => {
    renderSidebar(listHost, editorHost, state(), handlers, true);
    listHost.querySelectorAll<HTMLButtonElement>('.ws-delete')[1].click();
    expect(handlers.remove).toHaveBeenCalledWith('b');
    expect(handlers.select).not.toHaveBeenCalled();
  });

  it('editor delete button removes the selected workspace', () => {
    const selected = ws('a', '알파');
    renderSidebar(listHost, editorHost, state({ selectedId: 'a', draft: selected }), handlers, true);
    editorHost.querySelector<HTMLButtonElement>('.actions .danger')!.click();
    expect(handlers.remove).toHaveBeenCalledWith('a');
  });

  it('has no editor delete button for a new workspace', () => {
    renderSidebar(listHost, editorHost, state({ draft: ws('') }), handlers, true);
    expect(editorHost.querySelector('.actions .danger')).toBeNull();
  });
});
