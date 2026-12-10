const settingsKey = 'skill-mirror.settings.v1';
const defaultSettings = {defaultAction: 'copy', selectNewSkills: true};
let settings = {...defaultSettings};
let settingsLoadError = '';
try {
  const value = JSON.parse(localStorage.getItem(settingsKey) || '{}');
  if (!value || typeof value !== 'object' || Array.isArray(value)) throw new Error('invalid settings format');
  if (value.defaultAction === 'copy' || value.defaultAction === 'mirror') settings.defaultAction = value.defaultAction;
  if (typeof value.selectNewSkills === 'boolean') settings.selectNewSkills = value.selectNewSkills;
} catch (error) { settingsLoadError = `Could not load settings: ${error.message}`; }

const storageKey = 'skill-mirror.source-folders.v1';
const sourcesEl = document.querySelector('#sources');
const errorEl = document.querySelector('#source-error');
const addButton = document.querySelector('#add-source');
let sources = [];
let nextID = 0;

function element(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}
function showError(message) { errorEl.textContent = message; errorEl.hidden = !message; }
function saveSources() {
  try { localStorage.setItem(storageKey, JSON.stringify(sources.map(source => source.path))); }
  catch (error) { showError(`Could not save source folders: ${error.message}`); }
}
function updateCounts() {
  const skills = sources.flatMap(source => source.error ? [] : (source.skills || []));
  const selected = skills.filter(skill => skill.selected).length;
  document.querySelector('#skill-count').textContent = `${selected} of ${skills.length} selected`;
  document.querySelector('#summary-count').textContent = `${selected} ${selected === 1 ? 'skill' : 'skills'}`;
  document.querySelector('#total-skills').textContent = `${skills.length} skills`;
  document.querySelector('#source-total').textContent = `across ${sources.length} source ${sources.length === 1 ? 'folder' : 'folders'}`;
  document.querySelector('#folder-count').textContent = `${sources.length} ${sources.length === 1 ? 'FOLDER' : 'FOLDERS'}`;
  updateCopyButton();
}
function makeSource(data) {
  return {...data, id: ++nextID, expanded: true, skills: (data.skills || []).map(skill => ({...skill, selected: settings.selectNewSkills}))};
}
async function refreshSource(source) {
  try {
    const data = await window.go.main.App.LoadSource(source.path);
    const old = new Map((source.skills || []).map(skill => [skill.path, skill.selected]));
    source.skills = data.skills.map(skill => ({...skill, selected: old.has(skill.path) ? old.get(skill.path) : settings.selectNewSkills}));
    source.error = '';
  } catch (error) { source.error = String(error); }
}
function render() {
  sourcesEl.replaceChildren();
  if (!sources.length) sourcesEl.append(element('p', 'empty-sources', 'Add a folder to load its skills. Each skill should be in its own folder containing a SKILL.md file.'));
  sources.forEach(source => {
    const group = element('section', 'source-group');
    const header = element('div', 'folder-box');
    const icon = element('div', 'folder-icon', '▱');
    const details = element('div', 'folder-details');
    details.append(element('strong', '', source.name), element('span', '', source.path));
    const refresh = element('button', 'button subtle', 'Refresh');
    refresh.type = 'button'; refresh.title = `Reload skills from ${source.path}`;
    refresh.addEventListener('click', async () => {
      refresh.disabled = true; showError('');
      await refreshSource(source);
      render();
      refresh.disabled = false;
    });
    const remove = element('button', 'remove-source', '×');
    remove.type = 'button'; remove.setAttribute('aria-label', `Remove ${source.name} source folder`);
    remove.addEventListener('click', () => { sources = sources.filter(item => item !== source); showError(''); saveSources(); render(); });
    header.append(icon, details, refresh, remove); group.append(header);
    if (source.error) group.append(element('p', 'folder-error', `Unable to load this folder: ${source.error}`));
    else {
      const toolbar = element('div', 'skills-toolbar source-toolbar');
      const label = element('label', 'select-all');
      const selectAll = element('input'); selectAll.type = 'checkbox'; selectAll.disabled = !source.skills.length;
      const selected = source.skills.filter(skill => skill.selected).length;
      selectAll.checked = source.skills.length > 0 && selected === source.skills.length;
      selectAll.indeterminate = selected > 0 && selected < source.skills.length;
      selectAll.addEventListener('change', () => { source.skills.forEach(skill => { skill.selected = selectAll.checked; }); render(); });
      label.append(selectAll, document.createTextNode(' Select all in this folder'));
      const collapse = element('button', 'collapse-folder', source.expanded ? 'Collapse ⌃' : 'Expand ⌄');
      collapse.type = 'button'; collapse.setAttribute('aria-expanded', String(source.expanded)); collapse.setAttribute('aria-controls', `skills-${source.id}`);
      collapse.addEventListener('click', () => { source.expanded = !source.expanded; render(); });
      toolbar.append(label, collapse); group.append(toolbar);
      const list = element('div', 'skills-list'); list.id = `skills-${source.id}`; list.hidden = !source.expanded;
      list.setAttribute('aria-label', `Skills in ${source.name}`);
      if (!source.skills.length) list.append(element('p', 'empty-sources', 'No skills found. Add folders containing SKILL.md, then refresh.'));
      source.skills.forEach(skill => {
        const row = element('label', 'skill-row'); const checkbox = element('input', 'skill-check'); checkbox.type = 'checkbox'; checkbox.checked = skill.selected;
        checkbox.addEventListener('change', () => { skill.selected = checkbox.checked; updateCounts(); const n = source.skills.filter(s => s.selected).length; selectAll.checked = n === source.skills.length; selectAll.indeterminate = n > 0 && n < source.skills.length; });
        const text = element('span'); text.append(element('strong', '', skill.name), element('small', '', skill.path));
        row.append(checkbox, element('span', 'skill-glyph', '✳'), text); list.append(row);
      });
      group.append(list);
    }
    sourcesEl.append(group);
  });
  updateCounts();
  renderLibrary();
}
addButton.addEventListener('click', async () => {
  addButton.disabled = true; showError('');
  try {
    const data = await window.go.main.App.ChooseSource();
    if (!data) return;
    if (sources.some(source => source.path === data.path)) { showError('This source folder has already been added.'); return; }
    sources.push(makeSource(data)); saveSources(); render();
  } catch (error) { showError(`Could not add source folder: ${error}`); }
  finally { addButton.disabled = false; }
});
async function init() {
  let paths = [];
  try { const saved = JSON.parse(localStorage.getItem(storageKey) || '[]'); if (Array.isArray(saved)) paths = saved.filter(path => typeof path === 'string'); }
  catch (error) { showError(`Could not load saved source folders: ${error.message}`); }
  for (const path of paths) {
    try { sources.push(makeSource(await window.go.main.App.LoadSource(path))); }
    catch (error) { sources.push(makeSource({path, name: path.split(/[\\/]/).filter(Boolean).pop() || path, error: String(error)})); }
  }
  render();
}

const destinationStorageKey = 'skill-mirror.destinations.v1';
const destinationsEl = document.querySelector('#destinations');
const destinationError = document.querySelector('#destination-error');
const addDestinationButton = document.querySelector('#add-destination');
let destinations = [];

function showDestinationError(message) {
  destinationError.textContent = message;
  destinationError.hidden = !message;
}
function saveDestinations() {
  try {
    localStorage.setItem(destinationStorageKey, JSON.stringify(destinations.map(({path, selected}) => ({path, selected}))));
  } catch (error) { showDestinationError(`Could not save destinations: ${error.message}`); }
}
function renderDestinations() {
  destinationsEl.replaceChildren();
  if (!destinations.length) destinationsEl.append(element('p', 'empty-sources', 'Add a destination folder to choose where skills will go.'));
  destinations.forEach(destination => {
    const row = element('div', 'destination');
    const icon = element('div', 'agent-logo destination-icon', '▱');
    const info = element('div', 'agent-info');
    info.append(element('strong', '', destination.name), element('span', '', destination.path));
    if (destination.error) info.append(element('span', 'destination-unavailable', `Unavailable: ${destination.error}`));
    const label = element('label', 'destination-select');
    const checkbox = element('input'); checkbox.type = 'checkbox'; checkbox.checked = destination.selected && !destination.error; checkbox.disabled = !!destination.error;
    checkbox.setAttribute('aria-label', `Select ${destination.name} destination`);
    checkbox.addEventListener('change', () => { destination.selected = checkbox.checked; saveDestinations(); renderDestinations(); });
    label.append(checkbox);
    const remove = element('button', 'remove-source', '×'); remove.type = 'button';
    remove.setAttribute('aria-label', `Remove ${destination.name} destination`);
    remove.addEventListener('click', () => { destinations = destinations.filter(item => item !== destination); showDestinationError(''); saveDestinations(); renderDestinations(); });
    row.append(icon, info, label, remove); destinationsEl.append(row);
  });
  const selected = destinations.filter(destination => destination.selected && !destination.error).length;
  document.querySelector('#destination-count').textContent = `${selected} ${selected === 1 ? 'destination' : 'destinations'}`;
  document.querySelector('#total-destinations').textContent = `${destinations.length} ${destinations.length === 1 ? 'destination' : 'destinations'}`;
  updateCopyButton();
}
addDestinationButton.addEventListener('click', async () => {
  addDestinationButton.disabled = true; showDestinationError('');
  try {
    const data = await window.go.main.App.ChooseDestination();
    if (!data) return;
    if (destinations.some(destination => destination.path === data.path)) { showDestinationError('This destination folder has already been added.'); return; }
    destinations.push({...data, selected: true}); saveDestinations(); renderDestinations();
  } catch (error) { showDestinationError(`Could not add destination folder: ${error}`); }
  finally { addDestinationButton.disabled = false; }
});
async function initDestinations() {
  let saved = [];
  try {
    const value = JSON.parse(localStorage.getItem(destinationStorageKey) || '[]');
    if (Array.isArray(value)) saved = value.filter(item => item && typeof item.path === 'string');
  } catch (error) { showDestinationError(`Could not load saved destinations: ${error.message}`); }
  for (const item of saved) {
    try { destinations.push({...await window.go.main.App.LoadDestination(item.path), selected: item.selected !== false}); }
    catch (error) { destinations.push({path: item.path, name: item.path.split(/[\\/]/).filter(Boolean).pop() || item.path, selected: item.selected !== false, error: String(error)}); }
  }
  renderDestinations();
}

const copyButton = document.querySelector('#copy-skills');
const copyResults = document.querySelector('#copy-results');
let copying = false;
let action = 'copy';
const actionChoices = [...document.querySelectorAll('.choice[data-action]')];
function selectAction(choice) {
  if (copying) return;
  action = choice.dataset.action;
  actionChoices.forEach(item => {
    const selected = item === choice;
    item.classList.toggle('selected', selected);
    item.setAttribute('aria-checked', String(selected));
    item.tabIndex = selected ? 0 : -1;
    item.querySelector('.radio').classList.toggle('selected-radio', selected);
  });
  copyButton.firstChild.nodeValue = action === 'copy' ? 'Copy skills ' : 'Mirror skills ';
  copyResults.hidden = true;
}
actionChoices.forEach((choice, index) => {
  choice.addEventListener('click', () => selectAction(choice));
  choice.addEventListener('keydown', event => {
    if (event.key === ' ' || event.key === 'Enter') { event.preventDefault(); selectAction(choice); }
    if (['ArrowRight', 'ArrowDown', 'ArrowLeft', 'ArrowUp'].includes(event.key)) {
      event.preventDefault(); const next = actionChoices[(index + 1) % actionChoices.length]; selectAction(next); next.focus();
    }
  });
});
function selectedSkills() {
  return sources.flatMap(source => source.error ? [] : source.skills.filter(skill => skill.selected).map(skill => ({source: source.path, name: skill.name})));
}
function selectedDestinations() { return destinations.filter(destination => destination.selected && !destination.error).map(destination => destination.path); }
function updateCopyButton() {
  copyButton.disabled = copying || !selectedSkills().length || !selectedDestinations().length;
}
copyButton.addEventListener('click', async () => {
  const skills = selectedSkills(), targets = selectedDestinations();
  if (!skills.length || !targets.length || copying) return;
  copying = true; updateCopyButton(); copyResults.hidden = false; copyResults.replaceChildren(element('p', '', action === 'copy' ? 'Copying skills…' : 'Mirroring skills…'));
  try {
    const results = await (action === 'copy' ? window.go.main.App.CopySkills(skills, targets) : window.go.main.App.MirrorSkills(skills, targets));
    const historyError = recordActivity(action, skills, results);
    const completed = results.filter(result => result.status === (action === 'copy' ? 'copied' : 'mirrored')).length;
    const unchanged = results.filter(result => result.status === 'unchanged').length;
    const skipped = results.filter(result => result.status === 'skipped').length;
    const failed = results.filter(result => result.status === 'error').length;
    copyResults.replaceChildren(element('strong', '', `${action === 'copy' ? 'Copied' : 'Mirrored'} ${completed}${action === 'mirror' ? ` · Already mirrored ${unchanged}` : ''} · Skipped ${skipped} · Failed ${failed}`));
    if (historyError) copyResults.append(element('p', 'activity-message', historyError));
    results.filter(result => result.status !== 'copied' && result.status !== 'mirrored').forEach(result => {
      copyResults.append(element('p', '', `${result.skill} → ${result.destination}: ${result.message}`));
    });
  } catch (error) {
    const historyError = recordActivity(action, skills, [], String(error));
    copyResults.replaceChildren(element('p', '', `${action === 'copy' ? 'Copy' : 'Mirror'} failed: ${error}`));
    if (historyError) copyResults.append(element('p', 'activity-message', historyError));
  }
  finally { copying = false; updateCopyButton(); }
});
const activityStorageKey = 'skill-mirror.activity.v1';
let activity = [];
let activityLoadError = '';
try {
  const saved = JSON.parse(localStorage.getItem(activityStorageKey) || '[]');
  if (!Array.isArray(saved)) throw new Error('invalid history format');
  activity = saved;
} catch (error) { activityLoadError = `Could not load activity history: ${error.message}`; }

function recordActivity(operation, skills, results, error = '') {
  const entries = results.map((result, index) => ({...result, source: skills[index % skills.length]?.source || ''}));
  const run = {operation, time: new Date().toISOString(), entries, error};
  activity.unshift(run);
  try {
    // Do not overwrite unreadable history with an incomplete replacement.
    if (activityLoadError) throw new Error('existing history could not be loaded');
    localStorage.setItem(activityStorageKey, JSON.stringify(activity));
    renderActivity();
    return '';
  } catch (saveError) {
    renderActivity();
    return `Activity could not be saved: ${saveError.message}`;
  }
}
function renderActivity() {
  const list = document.querySelector('#activity-list');
  const error = document.querySelector('#activity-error');
  error.textContent = activityLoadError; error.hidden = !activityLoadError;
  list.replaceChildren();
  document.querySelector('#activity-count').textContent = `${activity.length} ${activity.length === 1 ? 'RUN' : 'RUNS'}`;
  if (!activity.length) {
    const empty = element('div', 'panel activity-empty');
    empty.append(element('strong', '', 'No activity yet'), element('p', '', 'Copy or mirror some skills and the results will appear here.'));
    list.append(empty); return;
  }
  activity.forEach(run => {
    const entries = Array.isArray(run.entries) ? run.entries : [];
    const details = element('details', 'panel activity-run');
    const heading = element('summary');
    const icon = element('div', 'activity-icon', run.operation === 'mirror' ? '↻' : '▣');
    const text = element('div', 'activity-main');
    const success = entries.filter(entry => entry.status === 'copied' || entry.status === 'mirrored').length;
    const skipped = entries.filter(entry => entry.status === 'skipped' || entry.status === 'unchanged').length;
    const failed = entries.filter(entry => entry.status === 'error').length;
    text.append(element('strong', '', run.operation === 'mirror' ? 'Mirror skills' : 'Copy skills'), element('small', '', run.error ? 'Run failed' : `${success} completed · ${skipped} skipped or already mirrored · ${failed} failed`));
    const date = new Date(run.time);
    const time = element('time', 'activity-date', Number.isNaN(date.getTime()) ? 'Unknown date' : date.toLocaleString());
    if (!Number.isNaN(date.getTime())) time.dateTime = run.time;
    heading.append(icon, text, time, element('span', 'activity-chevron', '›')); details.append(heading);
    const items = element('div', 'activity-items');
    if (run.error) items.append(element('p', 'folder-error', run.error));
    entries.forEach(entry => {
      const row = element('div', 'activity-item'); const info = element('div', 'activity-item-info');
      info.append(element('strong', '', entry.skill || 'Unknown skill'));
      info.append(element('small', '', `${entry.source || 'Unknown source'} → ${entry.destination || 'Unknown destination'}`));
      if (entry.message) info.append(element('small', entry.status === 'error' ? 'activity-message' : '', entry.message));
      const labels = {copied:'Copied', mirrored:'Mirrored', unchanged:'Already mirrored', skipped:'Skipped', error:'Failed'};
      row.append(info, element('span', `activity-status ${entry.status || ''}`, labels[entry.status] || 'Unknown'));
      items.append(row);
    });
    details.append(items); list.append(details);
  });
}
function renderLibrary() {
  const list = document.querySelector('#library-list');
  list.replaceChildren();
  const skillCount = sources.reduce((total, source) => total + (source.error ? 0 : source.skills.length), 0);
  document.querySelector('#library-count').textContent = `${skillCount} ${skillCount === 1 ? 'skill' : 'skills'} · ${sources.length} ${sources.length === 1 ? 'folder' : 'folders'}`;
  document.querySelector('#refresh-skills').disabled = sources.length === 0 || refreshingLibrary;
  if (!sources.length) {
    const empty = element('div', 'panel activity-empty');
    empty.append(element('strong', '', 'No source folders yet'), element('p', '', 'Add a source folder on the Overview page to see your skills here.'));
    list.append(empty); return;
  }
  sources.forEach(source => {
    const section = element('section', 'panel library-group');
    const head = element('div', 'library-head');
    const icon = element('div', 'folder-icon', '▱');
    const info = element('div', 'library-folder');
    info.append(element('strong', '', source.name), element('small', '', source.path));
    const count = element('span', 'library-badge', source.error ? 'Unavailable' : `${source.skills.length} ${source.skills.length === 1 ? 'skill' : 'skills'}`);
    head.append(icon, info, count); section.append(head);
    if (source.error) section.append(element('p', 'folder-error library-error', `Unable to load this folder: ${source.error}`));
    else if (!source.skills.length) section.append(element('p', 'library-empty', 'No skills found in this folder. Skills need their own folder containing SKILL.md.'));
    else {
      const list = element('div', 'library-skills');
      source.skills.forEach(skill => {
        const row = element('div', 'library-skill');
        const info = element('div', 'library-skill-info');
        info.append(element('strong', '', skill.name), element('small', '', skill.path));
        row.append(element('span', 'skill-glyph', '✳'), info); list.append(row);
      });
      section.append(list);
    }
    list.append(section);
  });
}
let refreshingLibrary = false;
document.querySelector('#refresh-skills').addEventListener('click', async () => {
  if (refreshingLibrary) return;
  refreshingLibrary = true; renderLibrary();
  await Promise.all(sources.map(refreshSource));
  refreshingLibrary = false; render();
});
function showPage(page) {
  for (const name of ['overview', 'skills', 'activity', 'settings']) {
    const active = name === page;
    document.querySelector(`#${name}-page`).hidden = !active;
    const nav = document.querySelector(`#nav-${name}`);
    nav.classList.toggle('active', active);
    if (active) nav.setAttribute('aria-current', 'page'); else nav.removeAttribute('aria-current');
  }
  document.querySelector('#page-title').textContent = {overview:'Overview', skills:'My skills', activity:'Activity', settings:'Settings'}[page];
  if (page === 'activity') renderActivity();
  if (page === 'skills') renderLibrary();
}
function navigate() { showPage(location.hash === '#activity' ? 'activity' : location.hash === '#skills' ? 'skills' : location.hash === '#settings' ? 'settings' : 'overview'); }
const defaultActionControl = document.querySelector('#default-action');
const selectNewSkillsControl = document.querySelector('#select-new-skills');
const settingsError = document.querySelector('#settings-error');
function displaySettings() {
  defaultActionControl.value = settings.defaultAction;
  selectNewSkillsControl.checked = settings.selectNewSkills;
  settingsError.textContent = settingsLoadError;
  settingsError.hidden = !settingsLoadError;
}
function saveSettings(next) {
  try {
    // Preserve unreadable stored preferences instead of silently overwriting them.
    if (settingsLoadError) throw new Error('stored settings could not be loaded');
    localStorage.setItem(settingsKey, JSON.stringify(next));
    settings = next;
    displaySettings();
    return true;
  } catch (error) {
    displaySettings();
    settingsError.textContent = `Could not save settings: ${error.message}`;
    settingsError.hidden = false;
    return false;
  }
}
defaultActionControl.addEventListener('change', () => {
  if (saveSettings({...settings, defaultAction: defaultActionControl.value}) && !copying) {
    const choice = actionChoices.find(item => item.dataset.action === settings.defaultAction);
    if (choice) selectAction(choice);
  }
});
selectNewSkillsControl.addEventListener('change', () => {
  saveSettings({...settings, selectNewSkills: selectNewSkillsControl.checked});
});
displaySettings();
const initialChoice = actionChoices.find(choice => choice.dataset.action === settings.defaultAction);
if (initialChoice) selectAction(initialChoice);
const currentVersionEl = document.querySelector('#current-version');
const checkUpdatesButton = document.querySelector('#check-updates');
const updateStatus = document.querySelector('#update-status');
const installUpdateButton = document.querySelector('#install-update');
const confirmation = document.querySelector('#update-confirmation');
const confirmUpdate = document.querySelector('#confirm-update');
const cancelUpdate = document.querySelector('#cancel-update');
let availableVersion = '';
async function loadVersion() {
  try {
    const info = await window.go.main.App.GetVersion();
    currentVersionEl.textContent = info.current;
    document.querySelector('#sidebar-version').textContent = info.current;
    const error = await window.go.main.App.TakeUpdateError();
    if (error) updateStatus.textContent = `Previous update failed: ${error}`;
  } catch (error) { currentVersionEl.textContent = `Unavailable: ${error}`; }
}
checkUpdatesButton.addEventListener('click', async () => {
  checkUpdatesButton.disabled = true; availableVersion = ''; installUpdateButton.hidden = true; confirmation.hidden = true;
  updateStatus.textContent = 'Checking for updates…';
  try {
    const info = await window.go.main.App.CheckForUpdates();
    updateStatus.textContent = info.available ? `${info.latest} is available.` : `You’re up to date. Latest release: ${info.latest}.`;
    if (info.available) { availableVersion = info.latest; installUpdateButton.hidden = false; }
  } catch (error) { updateStatus.textContent = `Could not check for updates: ${error}`; }
  finally { checkUpdatesButton.disabled = false; }
});
installUpdateButton.addEventListener('click', () => {
  if (!availableVersion) return;
  document.querySelector('#update-confirmation-text').textContent = `Install ${availableVersion}? The app will close and restart after the download is verified.`;
  confirmation.hidden = false; installUpdateButton.hidden = true; confirmUpdate.focus();
});
cancelUpdate.addEventListener('click', () => { confirmation.hidden = true; installUpdateButton.hidden = false; installUpdateButton.focus(); });
confirmUpdate.addEventListener('click', async () => {
  if (!availableVersion) return;
  confirmUpdate.disabled = true; cancelUpdate.disabled = true; checkUpdatesButton.disabled = true;
  updateStatus.textContent = 'Downloading and verifying update…';
  try { await window.go.main.App.InstallUpdate(availableVersion); updateStatus.textContent = 'Update ready. Restarting…'; }
  catch (error) { updateStatus.textContent = `Could not install update: ${error}`; confirmation.hidden = true; installUpdateButton.hidden = false; }
  finally { confirmUpdate.disabled = false; cancelUpdate.disabled = false; checkUpdatesButton.disabled = false; }
});
loadVersion();
window.addEventListener('hashchange', navigate);
navigate();
init();
initDestinations();
