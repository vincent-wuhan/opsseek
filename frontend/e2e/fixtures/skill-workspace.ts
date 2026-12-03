import { mount } from 'svelte';
import SkillImportDialog from '../../src/features/skill/SkillImportDialog.svelte';

const scope = { id: 'platform', name: '平台', type: 'platform' };
const editing = location.search.includes('edit');
mount(SkillImportDialog, {
  target: document.getElementById('fixture')!,
  props: {
    create: !editing,
    scopeId: scope.id,
    scopes: [scope],
    onCancel: () => {},
    workspace: editing
      ? {
          key: 'edit',
          title: '编辑技能',
          scopeId: scope.id,
          files: [
            {
              path: 'SKILL.md',
              content: btoa(
                '---\nname: demo-skill\ndescription: Demo skill\nmetadata:\n  version: "1.0.0"\n---\n'
              )
            }
          ]
        }
      : null
  }
});
