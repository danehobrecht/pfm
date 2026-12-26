" pfm: type : for a menu of symbols, the same menu as at the pfm> prompt.
" The menu narrows as you type, as :su for Σ sum. Enter or Tab inserts the
" symbol; the arrows choose another. A row ending in … needs a value: Enter
" opens it, then Enter again takes the default, dim, or type just the value,
" as 0 after sub for ₖ₌₀. A space or a second colon closes the menu.

if exists('b:did_ftplugin')
  finish
endif
let b:did_ftplugin = 1
setlocal comments=:# commentstring=#\ %s

let s:file = expand('<sfile>:p:h:h') . '/symbols.txt'

" s:names holds [symbol, name] pairs in the prompt's order; s:raise and
" s:lower map a plain character to its superscript or subscript.
if !exists('s:names')
  let s:names = []
  let s:fills = []
  let s:raise = {}
  let s:lower = {}
  for s:line in readfile(s:file)
    " Cut at the spaces by byte, since the repeat bar joins the space before it.
    let s:i = stridx(s:line, ' ')
    let s:j = stridx(s:line, ' ', s:i + 1)
    let [s:kind, s:a, s:b] = [s:line[: s:i - 1], s:line[s:i + 1 : s:j - 1], s:line[s:j + 1 :]]
    if s:kind ==# 'sym'
      call add(s:names, [s:a, s:b])
    elseif s:kind ==# 'fill'
      call add(s:fills, [s:a, split(s:b)])
    elseif s:kind ==# 'raise'
      let s:raise[s:a] = s:b
    else
      let s:lower[s:a] = s:b
    endif
  endfor
endif

setlocal completeopt=menuone,noinsert
inoremap <buffer> <expr> <CR> pumvisible() ? "\<C-y>" : "\<CR>"
inoremap <buffer> <expr> <Tab> pumvisible() ? "\<C-y>" : "\<Tab>"
augroup pfm_menu
  autocmd! * <buffer>
  autocmd TextChangedI,TextChangedP <buffer> call s:menu()
augroup END

" s:menu opens, narrows, or closes the menu for the name after a colon.
function! s:menu() abort
  let before = getline('.')[: col('.') - 2]
  let m = matchlist(before, '\(.\?\)\([A-Za-z0-9]*\):\([A-Za-z0-9=+/-]*\)$')
  " No menu after a closing colon, as in :sum:, or for a digit just after the
  " colon, as in the ratio 3:4, since no name starts with one.
  if empty(m) || (m[3] ==# '' && m[2] !=# '' && m[1] ==# ':') || m[3] =~# '^\d'
    if pumvisible()
      call complete(col('.'), [])
    endif
    return
  endif
  let items = s:matches(m[3], m[1] . m[2] =~# '\(^\|\A\)log$')
  call complete(col('.') - len(m[3]) - 1, items)
endfunction

" s:make writes a value as a power, sub, or base makes it: power n-1 is ⁿ⁻¹.
" It returns '' if a character cannot be written that way.
function! s:make(name, value) abort
  let map = a:name ==# 'power' ? s:raise : s:lower
  let out = ''
  for c in split(a:value, '\zs')
    if !has_key(map, c) || (a:name ==# 'base' && c !~# '\d')
      return ''
    endif
    let out .= map[c]
  endfor
  return out
endfunction

function! s:item(sym, name, word, dim) abort
  let it = {'word': a:word, 'abbr': ' ' . a:sym . '  ' . a:name . ' ', 'equal': 1}
  if a:dim
    let it.abbr_hlgroup = 'Comment'
  endif
  return it
endfunction

" s:matches lists the rows for the name typed so far, in the prompt's order.
" A row that needs a value comes first once its name is typed: sub shows its
" default, ₖ₌₁, dim, and sub0 shows ₖ₌₀, though a name like subtract, for subt,
" goes before it, and so does subscript, for subs. Then come names that start
" with what was typed, then rows that need a value and start with it, as sub…
" for su, then names that contain it.
" Each symbol shows once, by its first name to match.
" Just after log, sub makes a base: log₂.
function! s:matches(typed, log) abort
  let [now, open, off] = [[], [], []]
  for [value, names] in s:fills
    let kind = names[0]
    if kind ==# 'sub' && a:log
      let [kind, value] = ['base', '2']
    endif
    let ex = s:make(kind, value)
    " The longest name that starts what was typed, and the first that it starts.
    let name = ''
    let longer = ''
    for n in names
      if stridx(a:typed, n) == 0 && len(n) > len(name)
        let name = n
      endif
      if stridx(n, a:typed) == 0 && longer ==# ''
        let longer = n
      endif
    endfor
    if a:typed ==# name && name !=# ''
      call add(now, s:item(ex, name . '…', ex, 1))
      continue
    endif
    if longer !=# ''
      call add(open, s:item(ex, longer . '…', ':' . longer, 0))
    endif
    if name ==# ''
      continue
    endif
    let v = a:typed[len(name):]
    if kind ==# 'sub' && v !~# '='
      let v = 'k=' . v
    endif
    let sym = s:make(kind, v)
    if sym !=# ''
      call add(now, s:item(sym, name . '…', sym, 0))
    elseif longer ==# ''
      call add(off, s:item(ex, name . '…', ':' . a:typed, 1))
    endif
  endfor
  let seen = {}
  let start = []
  for [sym, name] in s:names
    if stridx(name, a:typed) == 0 && !has_key(seen, sym)
      call add(start, s:item(sym, name, sym, 0))
      let seen[sym] = 1
    endif
  endfor
  let within = []
  for [sym, name] in s:names
    if stridx(name, a:typed) > 0 && !has_key(seen, sym)
      call add(within, s:item(sym, name, sym, 0))
      let seen[sym] = 1
    endif
  endfor
  if !empty(now) && !has_key(now[0], 'abbr_hlgroup')
    return start + open + now + within + off
  endif
  return now + start + open + within + off
endfunction
