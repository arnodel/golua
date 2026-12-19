local function errtest(f)
    return function(...)
        local ok, err = pcall(f, ...)
        if ok then
            print"OK"
        else
            print(err)
        end
    end
end

do
    local function pf(...)
        print(string.find(...))
    end
    
    pf("a", "a", 1, true)
    --> =1	1

    pf("hello world!", "o w", 1, true)
    --> =5	7

    pf("xyzt", "yt", 1, true)
    --> =nil

    pf("1234 abc453", "%l+")
    --> =6	8

    pf("  foo=[a [lovely] day];", "(%w+)=(%b[])")
    --> =3	22	foo	[a [lovely] day]

    print(pcall(string.find, "abc", "(xx%1)"))
    --> ~false\t.*

    local errf = errtest(string.find)

    errf(1)
    --> ~2 arguments needed

    errf("x", "y", "z")
    --> ~must be an integer

    pf("x", "x", 3)
    --> =nil

    pf("x", "x", -10)
    --> =1	1

    pf("x", "y")
    --> =nil
end

do
    local function pm(...)
        print(string.match(...))
    end

    pm("Let me *stress* that I *am*", "%*.-%*")
    --> =*stress*

    pm("Let me *stress* that I *am*", "%*.-%*", 17)
    --> =*am*

    pm("Let me *stress* that I *am*", "%*(.-)%*")
    --> =stress

    pm("Let me *stress* that I *am*", "%*(.-)%*", 17)
    --> =am

    pm("A *bold* and an _underline_", "([*~_])(.-)%1")
    --> =*	bold

    pm("A *b_o_l_d* and an _under~line_", "([*~_])(.-)%1")
    --> =*	b_o_l_d

    pm("A *b_o_l_d* and an _under~line_", "([*~_])(.-)%1", 10)
    --> =_	under~line

    pm("abcd", "b", -100)
    --> =b

    local errm = errtest(string.match)

    errm("x")
    --> ~2 arguments needed

    errm("x", "%")
    --> ~malformed pattern
end

do
    local s = "hello world from Lua"
    for w in string.gmatch(s, "%a+") do
        print(w)
    end
    --> =hello
    --> =world
    --> =from
    --> =Lua

    local t = {}
    local s2 = "from=world, to=Lua"
    for k, v in string.gmatch(s2, "(%w+)=(%w+)") do
        t[k] = v
    end
    print(t.from, t.to)
    --> =world	Lua

    local errgm = errtest(string.gmatch)

    errgm()
    --> ~2 arguments needed

    errgm("x")
    --> ~2 arguments needed

    errgm("x", "%")
    --> ~malformed pattern

    for w in string.gmatch("abc", "b*") do
        print(w)
    end
    --> =
    --> =b
    --> =

    -- Lua 5.4 introduces an optional third argument to string.gmatch,
    -- specifying where to start the search.

    for w in string.gmatch(s, "%a+", 8) do
        print(w)
    end
    --> =orld
    --> =from
    --> =Lua

    for w in string.gmatch(s, "%a+", -1) do
        print(w)
    end
    --> =a

    for w in string.gmatch(s, "%a+", -7) do
        print(w)
    end
    --> =rom
    --> =Lua
   
    for w in string.gmatch(s, "%a+", -100) do
        print(w)
    end
    --> =hello
    --> =world
    --> =from
    --> =Lua
end

do
    local function pgs(...)
        print(string.gsub(...))
    end

    pgs("hello world", "(%w+)", "%1 %1")
    --> =hello hello world world	2

    pgs("hello world", "%w+", "%0 %0", 1)
    --> =hello hello world	1

    pgs("hello world from Lua", "(%w+)%s*(%w+)", "%2 %1")
    --> =world hello Lua from	2

    local function getenv(v)
        if v == "HOME" then
            return "/home/roberto"
        elseif v == "USER" then
            return "roberto"
        end
    end

    pgs("home = $HOME, user = $USER", "%$(%w+)", getenv)
    --> =home = /home/roberto, user = roberto	2

    pgs("4+5 = $return 4+5$", "%$(.-)%$",
                      function (s)
                          return load(s)()
                      end
    )
    --> =4+5 = 9	1

    local t = {name="lua", version="5.3"}
    pgs("$name-$version.tar.gz", "%$(%w+)", t)
    --> =lua-5.3.tar.gz	2

    local errgs = errtest(string.gsub)

    errgs()
    --> ~3 arguments needed

    errgs("x", "y")
    --> ~3 arguments needed

    errgs("x", "y", "z", "t")
    --> ~must be an integer

    errgs("x", "%", "z")
    --> ~malformed pattern

    pgs("xyz", "()y()", "%1-%2")
    --> =x2-3z	1

    errgs("xyz", "(x)", "%2")
    --> ~invalid capture index

    pgs("xyz", "xyz", "%%")
    --> =%	1

    errgs("xyz", "xyz", "%x %%")
    --> ~invalid.*%

    local replt = {}
    setmetatable(replt, {__index=function() error("boo") end})
    errgs("xyz", "xyz", replt)
    --> ~boo

    errgs("xyz", "xyz", function () error("baa") end)
    --> ~baa

    errgs("xyz", "xyz", false)
    --> ~must be a string, table or function
    
    errgs("z", "z", {z=true})
    --> ~invalid replacement

    pgs("z", "z", {z=false})
    --> =z	1

    pgs("abc", "b*", "Z")
    --> =ZaZcZ	4
end

do
    -- An initial position beyond the platform's int range clamps; it must not
    -- wrap to a small position.
    print(string.find("abc", "b", math.mininteger))
    --> =2	2

    print(string.find("abc", "b", math.maxinteger))
    --> =nil

    print(string.match("abc", "b", math.maxinteger))
    --> =nil

    print(string.gmatch("abc", "b", math.maxinteger)())
    --> =nil
end

do
    -- A start past the end of the subject never matches, even for an anchored
    -- pattern that matches the empty string. One past the last character is
    -- still a valid start.
    print(string.match("abc", "^", 5))
    --> =nil

    print(string.match("abc", "^", math.maxinteger))
    --> =nil

    print(string.match("", "^", 2))
    --> =nil

    print(string.match("abc", "^", 4) == "")
    --> =true

    -- A position capture past the end is nil, not a position.
    print(string.match("abc", "^()", 5))
    --> =nil

    print(string.match("abc", "^()", 4))
    --> =4

    -- The start is checked before the pattern is read, as in find.
    print(pcall(string.match, "abc", "[", 5))
    --> =true	nil

    print(pcall(string.find, "abc", "[", 5))
    --> =true	nil
end

do
    -- A '^' at the start of a gsub pattern anchors it: the pattern is tried
    -- once, at the start of the subject.
    local s = "worktrees/ldv-113"

    print(s:gsub("^/+", ""))
    --> =worktrees/ldv-113	0

    print(string.gsub(s, "^/", ""))
    --> =worktrees/ldv-113	0

    print(string.gsub(s, "^/+", "", 1))
    --> =worktrees/ldv-113	0

    print(("//a/b"):gsub("^/+", "-"))
    --> =-a/b	1

    print(("a//b//c"):gsub("^/+", ""))
    --> =a//b//c	0

    print((s:gsub("^/+", "")):gsub("/+$", ""))
    --> =worktrees/ldv-113	0

    print(s:gsub("^x*", "-"))
    --> =-worktrees/ldv-113	1

    print(s:gsub("^", ">"))
    --> =>worktrees/ldv-113	1

    print(("aaa"):gsub("^a", "b"))
    --> =baa	1

    print(("aaa"):gsub("^a", "b", 5))
    --> =baa	1

    print(("aaa"):gsub("^a*$", "X"))
    --> =X	1

    print(("aaa"):gsub("^(a)", "%1%1"))
    --> =aaaa	1

    print(("aaa"):gsub("^a", {a = "t"}))
    --> =taa	1

    print(("aaa"):gsub("^a", function(c) return c:upper() end))
    --> =Aaa	1

    -- The end anchor is unaffected.
    print(("a/b//"):gsub("/+$", ""))
    --> =a/b	1

    print(s:gsub("x*$", "-"))
    --> =worktrees/ldv-113-	1

    -- Not anchored: every match is replaced.
    print(("aaa"):gsub("a", "b"))
    --> =bbb	3

    -- A '^' that is not at the start of the pattern is a plain character.
    print(("a^b"):gsub("a^", "X"))
    --> =Xb	1
end

do
    -- In gmatch, a '^' at the start of the pattern is not an anchor: it
    -- matches itself.
    local function all(s, p)
        local t = {}
        for m in s:gmatch(p) do
            t[#t + 1] = m
        end
        return #t .. ":" .. table.concat(t, ",")
    end

    print(all("worktrees/ldv-113", "^/+"))
    --> =0:

    print(all("//a", "^/+"))
    --> =0:

    print(all("^a^a", "^a"))
    --> =2:^a,^a

    print(all("a^b", "^b"))
    --> =1:^b

    print(all("xx", "^x*"))
    --> =0:

    print(all("^xx^", "^x*"))
    --> =2:^xx,^
end
