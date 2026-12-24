-- Neovim with nothing but the CalcMark language server, for lsp.tape.
vim.o.swapfile = false
vim.o.termguicolors = true
vim.o.completeopt = 'menu,menuone,noinsert'
vim.o.shortmess = vim.o.shortmess .. 'c'
vim.filetype.add({ extension = { cm = 'calcmark' } })
vim.api.nvim_create_autocmd('FileType', {
  pattern = 'calcmark',
  callback = function(ev)
    vim.lsp.start({ name = 'calcmark', cmd = { vim.env.CM or './cm', 'lsp' }, root_dir = vim.fn.getcwd() })
    vim.bo[ev.buf].omnifunc = 'v:lua.vim.lsp.omnifunc'
    vim.keymap.set('n', 'K', vim.lsp.buf.hover, { buffer = ev.buf })
    vim.keymap.set('n', 'gd', vim.lsp.buf.definition, { buffer = ev.buf })
  end,
})
