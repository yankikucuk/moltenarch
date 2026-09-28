-- MoltenArch default neovim configuration: sane options and a colourscheme
-- that uses the terminal palette, so it follows the MoltenArch theme
-- automatically. Extend freely; ~/.config/nvim/lua/user.lua is loaded at
-- the end when it exists.

local opt = vim.opt
opt.number = true
opt.relativenumber = true
opt.cursorline = true
opt.signcolumn = "yes"
opt.scrolloff = 6
opt.wrap = false
opt.tabstop = 4
opt.shiftwidth = 4
opt.expandtab = false
opt.smartindent = true
opt.ignorecase = true
opt.smartcase = true
opt.incsearch = true
opt.hlsearch = true
opt.splitright = true
opt.splitbelow = true
opt.undofile = true
opt.updatetime = 250
opt.clipboard = "unnamedplus"
opt.mouse = "a"
opt.termguicolors = false -- keep the terminal's 16 colours: the theme sets them
opt.laststatus = 2
opt.showmode = false

vim.g.mapleader = " "
local map = vim.keymap.set
map("n", "<leader>w", "<cmd>write<cr>", { desc = "Save" })
map("n", "<leader>q", "<cmd>quit<cr>", { desc = "Quit" })
map("n", "<leader>e", "<cmd>Explore<cr>", { desc = "File browser" })
map("n", "<leader>h", "<cmd>nohlsearch<cr>", { desc = "Clear search" })
map("n", "<C-h>", "<C-w>h")
map("n", "<C-j>", "<C-w>j")
map("n", "<C-k>", "<C-w>k")
map("n", "<C-l>", "<C-w>l")

-- Colours from the terminal palette (colour 5 is the pastel magenta, 4 the
-- pastel blue, 8 the dim grey). Terminal colour 0..15 indexes are used so
-- every MoltenArch theme recolours the editor without a plugin.
vim.cmd.colorscheme("default")
local hl = vim.api.nvim_set_hl
hl(0, "Normal", { ctermbg = "NONE" })
hl(0, "CursorLine", { ctermbg = 0 })
hl(0, "CursorLineNr", { ctermfg = 5, bold = true })
hl(0, "LineNr", { ctermfg = 8 })
hl(0, "StatusLine", { ctermfg = 15, ctermbg = 0, bold = true })
hl(0, "StatusLineNC", { ctermfg = 8, ctermbg = 0 })
hl(0, "VertSplit", { ctermfg = 8 })
hl(0, "WinSeparator", { ctermfg = 8 })
hl(0, "Visual", { ctermbg = 8 })
hl(0, "Search", { ctermfg = 0, ctermbg = 3 })
hl(0, "IncSearch", { ctermfg = 0, ctermbg = 5 })
hl(0, "Pmenu", { ctermfg = 15, ctermbg = 0 })
hl(0, "PmenuSel", { ctermfg = 0, ctermbg = 5 })
hl(0, "Comment", { ctermfg = 8, italic = true })
hl(0, "String", { ctermfg = 2 })
hl(0, "Keyword", { ctermfg = 5 })
hl(0, "Function", { ctermfg = 4 })
hl(0, "Type", { ctermfg = 6 })
hl(0, "Constant", { ctermfg = 3 })

opt.statusline = " %f %m%r%= %y  %l:%c  %p%% "

local user = vim.fn.stdpath("config") .. "/lua/user.lua"
if vim.uv.fs_stat(user) then
	dofile(user)
end
