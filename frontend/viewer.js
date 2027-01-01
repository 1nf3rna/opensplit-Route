import { Call, Events, Window } from '/wails/runtime.js'

const $ = selector => document.querySelector(selector)
const article = $('main article')
const pane = $('main')
const navigation = $('#navigation')
const menu = $('#section')
let headings = []
let tasks = []
let busy = false
let original = null
const editor = $('#editor')
const source = $('#source')
const output = $('#output')
const reference = $('#reference')

function showError(message) {
  $('#error').textContent = message
  $('#error').hidden = false
}

async function read(open) {
  if (busy) return
  busy = true
  $('#error').hidden = true
  try {
    const doc = await Call.ByName(open ? 'main.App.Open' : 'main.App.Reload')
    if (!doc) return // Cancelled file picker
    display(doc, open ? 0 : pane.scrollTop)
  } catch (err) {
    showError('Could not load route. ' + err)
  } finally {
    busy = false
  }
}

function populate(container, html, prefix) {
  container.innerHTML = html
  // Isolate route anchors from controls and from other copies of the route.
  container.querySelectorAll('[id]').forEach(el => { el.id = prefix + el.id })
  container.querySelectorAll('input:not([type=checkbox])').forEach(el => el.remove())
  container.querySelectorAll('input').forEach(box => {
    box.disabled = true
    box.closest('li')?.classList.add('task')
  })
  // Some notes wrap the entire route in a single disclosure.
  if (container.matches('article')) {
    const wrapper = container.querySelector(':scope > details:only-child')
    if (wrapper) wrapper.open = true
  }
  if (!container.textContent.trim() && !container.querySelector('img,hr,input')) {
    container.textContent = 'This route is empty.'
  }
}

function display(doc, scroll) {
  original = doc.source.replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n')
  $('#edit').disabled = false
  $('#filename').textContent = doc.name
  populate(article, doc.html, 'route-')
  headings = [...article.querySelectorAll('h1,h2,h3,h4,h5,h6')]
  menu.replaceChildren(new Option('Top of route', '0'))
  headings.forEach((h, i) => {
    menu.add(new Option(h.textContent.trim() || 'Untitled heading', i + 1))
  })
  menu.disabled = !headings.length
  tasks = [...article.querySelectorAll('input[type=checkbox]')]
  tasks.forEach(box => {
    box.disabled = false
    box.setAttribute('aria-label', box.parentElement.textContent.trim() || 'Route task')
  })
  updateProgress()
  pane.scrollTop = scroll
  trackHeading()
}

function updateProgress() {
  const done = tasks.filter(box => box.checked).length
  $('#count').textContent = tasks.length ? done + ' / ' + tasks.length + ' done' : ''
  $('#reset').hidden = !tasks.length
  $('#reset').disabled = tasks.every(box => box.checked === box.defaultChecked)
}

// The extra space below the last heading lets even short sections scroll to the top.
function trackHeading() {
  const top = pane.getBoundingClientRect().top + 28
  let current = 0
  for (const [i, h] of headings.entries()) {
    if (!h.getClientRects().length) continue
    if (h.getBoundingClientRect().top > top) break
    current = i + 1
  }
  menu.selectedIndex = current
  $('#prev').disabled = !current || pane.scrollTop === 0
  $('#next').disabled = current === headings.length
}

function jump(index) {
  if (index < 0 || index > headings.length) return
  if (!index) pane.scrollTop = 0
  else reveal(pane, headings[index - 1])
  trackHeading()
}

function reveal(scroller, target) {
  for (let el = target.parentElement; el !== scroller; el = el.parentElement) {
    if (el.tagName === 'DETAILS') el.open = true
  }
  scroller.scrollTop += target.getBoundingClientRect().top - scroller.getBoundingClientRect().top - 24
}

function followLink(event, scroller, prefix) {
  const link = event.target.closest('a')
  if (!link) return
  event.preventDefault()
  if (!link.hash) return
  const target = document.getElementById(prefix + link.hash.slice(1))
  if (target && scroller.contains(target)) reveal(scroller, target)
}
article.onclick = event => followLink(event, pane, 'route-')
output.onclick = event => followLink(event, output, 'preview-')
article.onchange = updateProgress
article.addEventListener('toggle', trackHeading, true)
pane.onscroll = trackHeading
window.onresize = trackHeading
menu.onchange = () => {
  jump(menu.selectedIndex)
  pane.focus()
}
$('#prev').onclick = () => jump(menu.selectedIndex - 1)
$('#next').onclick = () => jump(menu.selectedIndex + 1)
$('#open').onclick = () => read(true)
$('#reload').onclick = () => read(false)
$('#reset').onclick = () => {
  tasks.forEach(box => { box.checked = box.defaultChecked })
  updateProgress()
}
$('#pin').onclick = async event => {
  const button = event.currentTarget
  const pinned = button.getAttribute('aria-pressed') !== 'true'
  button.disabled = true
  try {
    await Window.SetAlwaysOnTop(pinned)
    button.setAttribute('aria-pressed', pinned)
  } catch (err) {
    showError('Could not change window pinning. ' + err)
  } finally {
    button.disabled = false
  }
}

let size = 17
function resize(delta) {
  const current = headings[menu.selectedIndex - 1]
  const before = current?.getBoundingClientRect().top
  size = Math.min(31, Math.max(13, size + delta))
  article.style.fontSize = size + 'px'
  $('#output article').style.fontSize = size + 'px'
  if (current && pane.scrollTop > 0) {
    pane.scrollTop += current.getBoundingClientRect().top - before
  }
  $('#smaller').disabled = size === 13
  $('#larger').disabled = size === 31
  trackHeading()
}
$('#smaller').onclick = () => resize(-2)
$('#larger').onclick = () => resize(2)

document.onkeydown = event => {
  if (!editor.hidden) {
    if (event.ctrlKey || event.metaKey) {
      const key = event.key.toLowerCase()
      if (['o', 'r', 's'].includes(key)) event.preventDefault()
      if (key === 's' && !$('#discard').open) save(event.shiftKey)
    }
    return
  }
  if (event.ctrlKey || event.metaKey) {
    const key = event.key.toLowerCase()
    if (key !== 'o' && key !== 'r') return
    event.preventDefault()
    read(key === 'o')
  } else if (event.target !== menu && !event.altKey && !event.shiftKey) {
    if (event.key === 'ArrowLeft' && !$('#prev').disabled) jump(menu.selectedIndex - 1)
    if (event.key === 'ArrowRight') jump(menu.selectedIndex + 1)
  }
}

function setMode(editing) {
  for (const el of [pane, navigation, $('#open'), $('#reload'), $('#edit'), $('#count')]) {
    el.hidden = editing
  }
  for (const el of [editor, $('#tools'), $('#cancel'), $('#save'), $('#save-as'), $('#status')]) {
    el.hidden = !editing
  }
  $('#error').hidden = true
  if (editing) {
    $('#reset').hidden = true
    source.value = original
    source.setSelectionRange(0, 0)
    source.scrollTop = 0
    source.oninput()
    showPreview(false)
  } else {
    source.value = ''
    $('#output article').replaceChildren()
    updateProgress()
    trackHeading()
    pane.focus()
  }
}

source.oninput = () => {
  $('#status').textContent = source.value === original ? 'Editing' : 'Unsaved changes'
}

function showPreview(preview) {
  source.hidden = preview
  output.hidden = !preview
  $('#write').setAttribute('aria-pressed', !preview)
  $('#preview').setAttribute('aria-pressed', preview)
  if (preview) output.focus()
  else source.focus()
}

function setBusy(value) {
  busy = value
  source.readOnly = value
  for (const id of ['#write', '#preview', '#save', '#save-as', '#cancel']) {
    $(id).disabled = value
  }
}

$('#edit').onclick = async () => {
  if (busy) return
  setBusy(true)
  try {
    await Call.ByName('main.App.SetEditing', true)
    setMode(true)
    if (!$('#examples').childElementCount) {
      const examples = await Call.ByName('main.App.Reference')
      $('#category').onchange = () => renderExamples(examples)
      renderExamples(examples)
    }
  } catch (err) {
    showError('Could not initialise editor. ' + err)
  } finally {
    setBusy(false)
  }
}

$('#write').onclick = () => showPreview(false)
$('#preview').onclick = async () => {
  if (busy || !output.hidden) return
  setBusy(true)
  $('#error').hidden = true
  try {
    const html = await Call.ByName('main.App.Preview', source.value)
    populate($('#output article'), html, 'preview-')
    showPreview(true)
    output.scrollTop = 0
  } catch (err) {
    showError('Could not preview route. ' + err)
  } finally {
    setBusy(false)
  }
}

async function save(saveAs) {
  if (busy) return
  setBusy(true)
  $('#error').hidden = true
  try {
    const doc = await Call.ByName('main.App.Save', source.value, saveAs)
    if (!doc) return
    setMode(false)
    display(doc, pane.scrollTop)
  } catch (err) {
    showError('Could not save route. ' + err)
  } finally {
    setBusy(false)
  }
}
$('#save').onclick = () => save(false)
$('#save-as').onclick = () => save(true)

async function cancel(closeWindow) {
  const dialog = $('#discard')
  if (busy || dialog.open) return
  if (source.value !== original) {
    dialog.returnValue = 'keep'
    dialog.showModal()
    await new Promise(resolve => dialog.addEventListener('close', resolve, { once: true }))
    if (dialog.returnValue !== 'discard') return
  }
  setBusy(true)
  try {
    await Call.ByName('main.App.SetEditing', false)
    setMode(false)
    if (closeWindow) await Window.Close()
  } catch (err) {
    showError('Could not close editor. ' + err)
  } finally {
    setBusy(false)
  }
}
$('#cancel').onclick = () => cancel(false)
Events.On('close-editor', () => cancel(true))

$('#guide').onclick = () => {
  reference.hidden = !reference.hidden
  $('#guide').setAttribute('aria-pressed', !reference.hidden)
}
reference.onclick = event => {
  if (event.target.closest('a')) event.preventDefault()
}

function renderExamples(examples) {
  const list = $('#examples')
  list.replaceChildren()
  for (const example of examples) {
    if (example.group !== $('#category').value) continue
    const item = document.createElement('section')
    const name = document.createElement('strong')
    name.textContent = example.name
    const syntax = document.createElement('pre')
    syntax.textContent = example.syntax
    const result = document.createElement('div')
    result.className = 'sample'
    populate(result, example.html, 'sample-')
    item.append(name, syntax, result)
    list.append(item)
  }
  list.scrollTop = 0
}

read(false)
