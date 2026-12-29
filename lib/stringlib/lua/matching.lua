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

    -- Plain searches and empty patterns report positions in the subject,
    -- not positions relative to init.
    pf("abcabc", "b", 3, true)
    --> =5	5

    pf("abcabc", "", 3)
    --> =3	2

    pf("abc", "", 4)
    --> =4	3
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
    --> =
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

-- gsub: a match at the start of the string replaced with nothing.  The
-- result is built from an empty string, which is not the same as no
-- substitution having been made.
do
    print(("hello"):gsub("^h", ""))
    --> =ello	1
    print(("hello"):gsub("he", ""))
    --> =llo	1
    print(("hello"):gsub("hello", ""))
    --> =	1
    print(("hello"):gsub(".", ""))
    --> =	5
    print(("luatest:12: message"):gsub("^.-:%d+: ", ""))
    --> =message	1
    print(("hello"):gsub("^h", function() return "" end))
    --> =ello	1
    print(("hello"):gsub("^h", {h = ""}))
    --> =ello	1
    -- No substitution: the string comes back as it is.
    print(("hello"):gsub("^h", function() return false end))
    --> =hello	1
    print(("hello"):gsub("x", ""))
    --> =hello	0
end

-- A reference to a position capture matches nothing
do
    print(string.find("a", "()%1"))
    --> =nil

    print(string.find("aa", "(a)()%2"))
    --> =nil

    print(string.match("aa", "()a%1"))
    --> =nil

    print(string.gsub("aa", "()%1", "x"))
    --> =aa	0

    for x in string.gmatch("aa", "()%1") do
        print(x)
    end
end

-- A pattern that is only an end anchor matches at the end of the string
do
    print(string.find("abc", "$"))
    --> =4	3

    print(string.find("abc", "$", 2))
    --> =4	3

    print(string.find("", "$"))
    --> =1	0

    print(string.find("abc", "$", 10))
    --> =nil

    print(string.gsub("abc", "$", "x"))
    --> =abcx	1

    for i in string.gmatch("abc", "()$") do
        print(i)
    end
    --> =4
end

-- gsub: a negative count replaces nothing, as in reference Lua.
-- Only a count that is left out means every match is replaced.
do
    print(string.gsub("abc", "%w", "x", -1))
    --> =abc	0
    print(string.gsub("abc", "%w", "x", -2))
    --> =abc	0
    print(string.gsub("abc", "%w", "x", math.mininteger))
    --> =abc	0
    print(string.gsub("abc", "", "-", -1))
    --> =abc	0
    print(string.gsub("abc", "%w", "x"))
    --> =xxx	3
    print(string.gsub("abc", "%w", "x", 0))
    --> =abc	0
    print(string.gsub("abc", "%w", "x", 1))
    --> =xbc	1
end
