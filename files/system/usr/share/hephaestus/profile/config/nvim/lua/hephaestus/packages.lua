local M = {}

M.specs = {
  { src = "https://github.com/nvim-lua/plenary.nvim", version = "74b06c6c75e4eeb3108ec01852001636d85a932b" },
  { src = "https://github.com/MunifTanjim/nui.nvim", version = "10fc361835c856ba4233ef5ea135b919bf3dce97" },
  { src = "https://github.com/nvim-tree/nvim-web-devicons", version = "a4ae0b8c865d28e45eb364168ec0548cc54ab82b" },
  { src = "https://github.com/catppuccin/nvim", name = "catppuccin", version = "0fc09c2756ba025daca0ade5134665cadd78c5c9" },
  { src = "https://github.com/folke/snacks.nvim", version = "c3c86b1f7bd0b5da81f04d6a36b137ae50f2f44e" },
  { src = "https://github.com/folke/todo-comments.nvim", version = "31e3c38ce9b29781e4422fc0322eb0a21f4e8668" },
  { src = "https://github.com/karb94/neoscroll.nvim", version = "c8d29979cb0cb3a2437a8e0ae683fd82f340d3b8" },
  { src = "https://github.com/mrjones2014/smart-splits.nvim", version = "3dac2b045fa6c7decd9ce0403df58eeb99397be0" },
  { src = "https://github.com/christoomey/vim-tmux-navigator", version = "fb217852efb294a50a10507fc8d53709696b6e23" },
  { src = "https://github.com/folke/flash.nvim", version = "5f0f270fdc7c5b0c21d903ee85b9cb06f2ac636a" },
  { src = "https://github.com/folke/which-key.nvim", version = "3aab2147e74890957785941f0c1ad87d0a44c15a" },
  { src = "https://github.com/numToStr/Comment.nvim", version = "e30b7f2008e52442154b66f7c519bfd2f1e32acb" },
  { src = "https://github.com/kylechui/nvim-surround", version = "8b47db616ef658b8fc27e61db2896aa2f40134de" },
  { src = "https://github.com/windwp/nvim-autopairs", version = "f44225babc62e66ab77e4a9ab3af5223cbe518e4" },
  { src = "https://github.com/cappyzawa/trim.nvim", version = "765360a6f6ac732f4c78c5c694f4b892a55b53ec" },
  { src = "https://github.com/mg979/vim-visual-multi", version = "a6975e7c1ee157615bbc80fc25e4392f71c344d4" },
  { src = "https://github.com/arnamak/stay-centered.nvim", version = "e1a63ccaf2584e97c0ef8e64f9654c9a80d983f6" },
  { src = "https://github.com/direnv/direnv.vim", version = "ab2a7e08dd630060cd81d7946739ac7442a4f269" },
  { src = "https://github.com/chrishrb/gx.nvim", version = "ba9c408fc0130fc4548760c3933a81b58fc50de8" },
  { src = "https://github.com/anuvyklack/middleclass", version = "9fab4d5bca67262614960960ca35c4740eb2be2c" },
  { src = "https://github.com/anuvyklack/animation.nvim", version = "fb77091ab72ec9971aee0562e7081182527aaa6a" },
  { src = "https://github.com/anuvyklack/windows.nvim", version = "c7492552b23d0ab30325e90b56066ec51242adc8" },
  { src = "https://github.com/NvChad/nvim-colorizer.lua", version = "72a05f62c52241bc7441c820eb53946f92b2e6a4" },
  { src = "https://github.com/stevearc/dressing.nvim", version = "2d7c2db2507fa3c4956142ee607431ddb2828639" },
  { src = "https://github.com/ethanholz/nvim-lastplace", version = "0bb6103c506315044872e0f84b1f736c4172bb20" },
  { src = "https://github.com/j-hui/fidget.nvim", version = "9e0201673e08e997e7cf52afca5565c70bd117f3" },
  { src = "https://github.com/ThePrimeagen/harpoon", version = "87b1a3506211538f460786c23f98ec63ad9af4e5" }, -- branch: harpoon2
  { src = "https://github.com/akinsho/bufferline.nvim", version = "655133c3b4c3e5e05ec549b9f8cc2894ac6f51b3" },
  { src = "https://github.com/folke/noice.nvim", version = "7bfd942445fb63089b59f97ca487d605e715f155" },
  { src = "https://github.com/sindrets/diffview.nvim", version = "4516612fe98ff56ae0415a259ff6361a89419b0a" },
  { src = "https://github.com/akinsho/git-conflict.nvim", version = "a1badcd070d176172940eb55d9d59029dad1c5a6" },
  { src = "https://github.com/lewis6991/gitsigns.nvim", version = "af9d944f1975414b5642cc189fb80af65f04d547" },
  { src = "https://github.com/nvim-lualine/lualine.nvim", version = "221ce6b2d999187044529f49da6554a92f740a96" },
  { src = "https://github.com/rmagatti/auto-session", version = "02a5588f677970a9bc784115c62bef9e5855499b" },
  { src = "https://github.com/glacambre/firenvim", version = "302c105ff79c51d3d362eb37210f95f65285926d" },
  { src = "https://github.com/niksingh710/leetcode.nvim", version = "cab77da208b0abca7070ef4213bc4cea1a339ada" }, -- held
  { src = "https://github.com/L3MON4D3/LuaSnip", version = "8f449f085441b134cc7c14f7b4cb55b881f6871a" },
  { src = "https://github.com/saghen/blink.cmp", version = "v1.10.2" },
  { src = "https://github.com/nvim-treesitter/nvim-treesitter", version = "ac130d8d0b6bbcd7e1bb77c350790739557b224b" }, -- held
  { src = "https://github.com/nvim-treesitter/nvim-treesitter-context", version = "020b45f4e7ae427bbd1f2379079c13b34319fd3b" },
  { src = "https://github.com/echasnovski/mini.ai", version = "813d10a43d5d4eda4816e6a27eb6bf6250f75ea8" },
  { src = "https://github.com/tpope/vim-sleuth", version = "be69bff86754b1aa5adcbb527d7fcd1635a84080" },
  { src = "https://github.com/mason-org/mason.nvim", version = "2a6940af80375532e5e9e7c1f2fc6319a1b7a69d" },
  { src = "https://github.com/WhoIsSethDaniel/mason-tool-installer.nvim", version = "443f1ef8b5e6bf47045cb2217b6f748a223cf7dc" },
  { src = "https://github.com/neovim/nvim-lspconfig", version = "69e09c3172550c5c345ebdde6e57e9967733c0d9" },
  { src = "https://github.com/stevearc/conform.nvim", version = "d016443b1275c990cb7b278777e1129ee403191f" },
  { src = "https://github.com/folke/trouble.nvim", version = "2013559c707ee997a205b29fb21cdde058bb9ad7" },
  { src = "https://github.com/rachartier/tiny-inline-diagnostic.nvim", version = "02804864ff560cf99be11ba4e5a0a7ef62f8593b" },
  { src = "https://github.com/nvimdev/lspsaga.nvim", version = "c7bd0de9c3eae7dbf4951ae0fecd8d763c98bad1" },
  { src = "https://github.com/kevinhwang91/promise-async", version = "119e8961014c9bfaf1487bf3c2a393d254f337e2" },
  { src = "https://github.com/kevinhwang91/nvim-ufo", version = "ab3eb124062422d276fae49e0dd63b3ad1062cfc" },
  { src = "https://github.com/mrcjkb/rustaceanvim", version = "cf246298eb02a506a4bdfbce69100b6760b20687" },
  { src = "https://github.com/saecki/crates.nvim", version = "c5c50753e2b067b0a78eb96e6b3abccd960f7b8d" },
  { src = "https://github.com/HakonHarnes/img-clip.nvim", version = "99848daf801789dbebe2192b475eb887d375002c" },
  { src = "https://github.com/iamcco/markdown-preview.nvim", version = "a923f5fc5ba36a3b17e289dc35dc17f66d0548ee" },
  { src = "https://github.com/MeanderingProgrammer/render-markdown.nvim", version = "d0eec75532054052517b493f70d9e804fb40a35c" },
  { src = "https://github.com/ellisonleao/glow.nvim", version = "5d5954b2f22e109d4a6eba8b2618c5b96e4ee7a2" },
  { src = "https://github.com/chomosuke/typst-preview.nvim", version = "b231e0e318378782b210ab57aaf7d81d3b0eea12" },
  { src = "https://github.com/mistweaverco/kulala.nvim", version = "0ed96c85dd6f43ded4735eaaa8f6fd1239bca8c0" },
  { src = "https://github.com/windwp/nvim-ts-autotag", version = "dbecc3dacf47cfb6a68c444fc2243034986a61ee" },
  { src = "https://github.com/folke/ts-comments.nvim", version = "a59d6092213447450191122c9346f309161504cb" },
  { src = "https://github.com/mistricky/codesnap.nvim", version = "fccc5c7a2a10ad04da83d0263d50dde7f6da2430" },
  { src = "https://github.com/vyfor/cord.nvim", version = "85f295e43550bc968b66d95d8bfd6e12bb17df08" },
  { src = "https://github.com/amitds1997/remote-nvim.nvim", version = "bd8c33df43484948c9c92a58aea28b844331ba2f" },
}

function M.setup()
  vim.g.firenvim_config = {
    globalSettings = { cmdline = "neovim", content = "text", priority = 0, selector = "textarea", takeover = "never" },
    localSettings = { [".*"] = { takeover = "never", cmdline = "neovim" } },
  }
  vim.g.rustaceanvim = { server = { auto_attach = function()
    local tools = require("hephaestus.tools")
    return tools.ready(tools.servers.rust_analyzer) and vim.fn.executable("rust-analyzer") == 1
  end } }
  vim.g.mkdp_echo_preview_url = 1
  vim.g.mkdp_open_to_the_world = 0
  vim.g.mkdp_browserfunc = "MkdpNoOp"
  vim.cmd("function! MkdpNoOp(url)\nendfunction")

  vim.api.nvim_create_autocmd("PackChanged", {
    callback = function(event)
      if event.data.kind ~= "install" and event.data.kind ~= "update" then return end
      local name, path = event.data.spec.name, event.data.path
      if name == "codesnap.nvim" then
        local result = vim.system({ "make" }, { cwd = path, text = true }):wait()
        if result.code ~= 0 then
          error("CodeSnap build failed: " .. (result.stderr or "") .. "\nRun make in " .. path .. " to retry.")
        end
      elseif name == "markdown-preview.nvim" then
        vim.cmd("packadd markdown-preview.nvim")
        vim.fn["mkdp#util#install_sync"]()
        local installed = false
        for _, binary in ipairs(vim.fn.glob(path .. "/app/bin/markdown-preview-*", false, true)) do
          if vim.fn.executable(binary) == 1 then installed = true end
        end
        assert(installed,
          "Markdown preview installation failed; retry :call mkdp#util#install_sync()")
      elseif name == "nvim-treesitter" and event.data.kind == "update" then
        vim.schedule(function() vim.cmd("TSUpdate") end)
      end
    end,
  })
  vim.pack.add(M.specs, { confirm = false, load = true })
end

return M
