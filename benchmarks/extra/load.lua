-- Lua source to time load on.  Each function returns a list of sources.

local function readfile(name)
  local f = assert(io.open(name))
  local src = f:read("a")
  f:close()
  return src
end

local function long(before, line, count, after)
  local lines = {}
  for i = 1, count do
    lines[i] = line:gsub("@", tostring(i))
  end
  return { before .. table.concat(lines) .. after }
end

return {
  -- What people write: many functions, none very long.
  programs = function()
    local srcs = {}
    for _, name in ipairs {
      "awfy/cd", "awfy/deltablue", "awfy/havlak", "awfy/json", "awfy/richards", "awfy/som",
      "clbg/fasta", "clbg/k-nucleotide", "clbg/regex-dna", "extra/life", "extra/md5",
    } do
      srcs[#srcs + 1] = readfile(name .. ".lua")
    end
    return srcs
  end,

  -- One long function each.  The work of loading it should grow in step with
  -- its length.

  -- A data file: straight-line code that uses thousands of registers.
  table = function()
    return long("return {\n", "{id = @, name = 'item @', pos = {@, 0}},\n", 2000, "}")
  end,

  -- Straight-line code that keeps copying and writing the same locals.
  statements = function()
    return long("local x, y = 1, 2\n", "x = f(y, x); y = x; x = y + @\n", 2000, "")
  end,

  -- Thousands of blocks.
  branches = function()
    return long("local x = 1\n", "if x > @ then x = x + 1 end\n", 2000, "")
  end,
}
