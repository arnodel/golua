do
    print(pcall(table.concat))
    --> ~^false\t.*value needed

    print(pcall(table.concat, "not a table"))
    --> ~^false\t.*must be a table

    print(pcall(table.concat, {}, {}))
    --> ~^false\t.*must be a string

    print(table.concat({1, 2, 3}, 0))
    --> =10203

    print(pcall(table.concat, {}, "--", false))
    --> ~^false\t.*must be an integer

    print(pcall(table.concat, {}, "--", 1, {}))
    --> ~^false\t.*must be an integer

    local t = {1, 2, 3}

    print(table.concat(t))
    --> =123

    print(table.concat(t, "--"))
    --> =1--2--3

    print(table.concat({}))
    --> =

    print(type(table.concat({})))
    --> =string

    print(table.concat({"foo"}))
    --> =foo

    print(table.concat(t, "", 2, 3))
    --> =23

    print(table.concat(t, "", 2, 2))
    --> =2

    print(table.concat(t, "", 3, 2))
    --> =

    t[-1]="hel"
    t[0]="lo"
    print(table.concat(t, "", -1, 1))
    --> =hello1

    print(pcall(table.concat, t, "", 2, 5))
    --> ~^false\t.*

    print(pcall(table.concat, {}, " ", 10, 10))
    --> ~false\t.*at index 10
end

do
    print(pcall(table.insert))
    --> ~^false\t.*2 arguments needed

    print(pcall(table.insert, 1, false))
    --> ~^false\t.*must be a table

    print(pcall(table.insert, {}, "hello", true))
    --> ~^false\t.*must be an integer

    local t = {1, 2, 3}
    table.insert(t, "foo")
    print(t[4])
    --> =foo

    table.insert(t, 2, 42)
    print(t[2], t[3], #t)
    --> =42	2	5

    print(pcall(table.insert, t, -1, 1))
    --> ~^false\t.*

    local tt = {}
    setmetatable(tt, {
        __len=function() return 3 end,
        __index=function() error("g", 0) end
    })
    print(pcall(table.insert, tt, 1, 12))
    --> =false	g

    local tt = {}
    setmetatable(tt, {
        __len=function() return 3 end,
        __index=function() return 2 end,
        __newindex=function() error("s", 0) end
    })
    print(pcall(table.insert, tt, 1, 12))
    --> =false	s

    print(pcall(table.insert, tt, 4, 123))
    --> =false	s
end

do
    print(pcall(table.move))
    --> ~^false\t.*4 arguments needed

    print(pcall(table.move, 1, 2, 3, 4))
    --> ~^false\t.*must be a table

    print(pcall(table.move, {}, true, 3, 4))
    --> ~^false\t.*must be an integer

    print(pcall(table.move, {}, 2, false, 4))
    --> ~^false\t.*must be an integer

    print(pcall(table.move, {}, 2, 3, "xxx"))
    --> ~^false\t.*must be an integer

    print(pcall(table.move, {}, 1, 2, 3, "bar"))
    --> ~^false\t.*must be a table

    local t = {1, 2, 3, 4}
    table.move(t, 2, 4, 3)
    print(table.concat(t))
    --> =12234

    table.move(t, 3, 5, 2)
    print(table.concat(t))
    --> =12344

    local u = {}
    print(table.concat(table.move(t, 1, 4, 1, u)))
    --> =1234

    -- Edge conditions
    print(pcall(table.move, {}, 0, 10, math.maxinteger - 9))
    --> ~false\t.*wrap around

    print(pcall(table.move, {}, -10, math.maxinteger, -20))
    --> ~false\t.*interval too large
end

do
    local t = table.pack(3, 2, 1, 4, 5)
    print(t.n, #t)
    --> =5	5
    print(table.concat(t))
    --> =32145
end

do
    print(pcall(table.remove))
    --> ~^false\t.*value needed

    print(pcall(table.remove, 1))
    --> ~^false\t.*must be a table

    print(pcall(table.remove, {}, true))
    --> ~^false\t.*must be an integer

    print(pcall(table.remove, {}, 2))
    --> ~^false\t.*out of range

    local t = {1, 2, 3, 4, 5}

    print(#t)
    --> =5

    print(table.remove(t))
    --> =5

    print(#t)
    --> =4

    print(table.remove(t))
    --> =4

    print(t[4])
    --> =nil

    print(#t)
    --> =3

    print(table.remove(t, 2))
    --> =2

    print(table.concat(t))
    --> =13

    print(table.remove({}))
    --> =nil

    print(table.remove({}, 0))
    --> =nil

    print(table.remove({}, 1))
    --> =nil

    print(table.remove(t, 3))
    --> =nil
          
    local tt = {}
    setmetatable(tt, {
        __len=function() return 3 end,
        __index=function() error("g", 0) end
    })
    print(pcall(table.remove, tt))
    --> =false	g

    local tt = {}
    setmetatable(tt, {
        __len=function() return 3 end,
        __index=function(n, i) return -i end,
        __newindex=function() error("s", 0) end
    })
    print(pcall(table.remove, tt))
    --> =false	s

    print(pcall(table.remove, tt, 2))
    --> =false	s
end

do
    print(pcall(table.sort))
    --> ~^false\t.*value needed

    print(pcall(table.sort, 1))
    --> ~^false\t.*must be a table

    local t = {3, 2, 4, 1, 5}
    table.sort(t)
    print(table.concat(t))
    --> =12345

    table.sort(t, function(x, y) return x > y end)
    print(table.concat(t))
    --> =54321

    local t = {"bar", "bat", "fur", "ball", "four"}
    table.sort(t)
    print(table.concat(t, " "))
    --> =ball bar bat four fur

    local tt = {}
    setmetatable(tt, {
        __len=function() return 3 end,
        __index=function() error("g", 0) end
    })
    print(pcall(table.sort, tt))
    --> =false	g

    local tt = {}
    setmetatable(tt, {
        __len=function() return 3 end,
        __index=function(n, i) return -i end,
        __newindex=function() error("s", 0) end
    })
    print(pcall(table.sort, tt))
    --> =false	s
end

do
    print(pcall(table.unpack))
    --> ~^false\t.*value needed

    print(pcall(table.unpack, 1))
    --> ~^false\t.*must be a table

    print(pcall(table.unpack, {}, "a"))
    --> ~^false\t.*must be an integer

    print(pcall(table.unpack, {}, 2, "a"))
    --> ~^false\t.*must be an integer

    print(table.unpack({3, 4, 1, 5}))
    --> =3	4	1	5

    print(table.unpack({1, 2, 3, 4, 5, 6}, 3, 5))
    --> =3	4	5

    print(table.unpack({3, 2, 1}, 3, 5))
    --> =1	nil	nil

    print(table.unpack({4, 3, 2}, -1, 1))
    --> =nil	nil	4

    local tt = {}
    setmetatable(tt, {
        __len=function() return 3 end,
        __index=function() error("g") end
    })
    print(pcall(table.unpack, tt))
    --> ~false\t.* g
end

-- table.create tests
do
    local t = table.create(5)
    print(type(t))
    --> =table
    print(#t)
    --> =0
end

do
    local t = table.create(3, 2)
    print(type(t))
    --> =table
    print(#t)
    --> =0
end

do
    local t = table.create(3)
    t[1] = "a"
    t[2] = "b"
    t[3] = "c"
    print(t[1], t[2], t[3])
    --> =a	b	c
    print(#t)
    --> =3
end

do
    local t = table.create(0)
    print(type(t))
    --> =table
end

do
    local t = table.create(0, 5)
    t["a"] = 1
    t["b"] = 2
    print(t["a"], t["b"])
    --> =1	2
end

do
    print(pcall(table.create))
    --> ~^false\t.*value needed
end

do
    print(pcall(table.create, -1))
    --> ~^false\t.*out of range
end

do
    print(pcall(table.create, 5, -1))
    --> ~^false\t.*out of range
end

do
    print(pcall(table.create, "foo"))
    --> ~^false\t.*must be an integer
end

-- table.unpack returns up to a million values, like the reference
-- implementation, whose limit is the size of its stack
do
    local t = {}
    for i = 1, 2000 do t[i] = i end
    print(select("#", table.unpack(t)), select(2000, table.unpack(t)))
    --> =2000	2000

    print(select("#", table.unpack({}, 1, 1000000)))
    --> =1000000

    print(pcall(table.unpack, {}, 1, 1000001))
    --> ~^false\t.*too many values to unpack
end

-- nil for an optional argument is the same as leaving it out.
do
    print(table.concat({1, 2, 3}, nil))
    --> =123

    print(table.concat({1, 2, 3}, nil, 2))
    --> =23

    print(table.concat({1, 2, 3}, ",", nil, 2))
    --> =1,2

    print(table.concat({1, 2, 3}, ",", 2, nil))
    --> =2,3

    print(table.unpack({1, 2, 3}, nil))
    --> =1	2	3

    print(table.unpack({1, 2, 3}, nil, 2))
    --> =1	2

    print(table.remove({1, 2}, nil))
    --> =2

    print(#table.move({1}, 1, 1, 2, nil))
    --> =2

    print(#table.create(3, nil))
    --> =0

    -- table.insert counts its arguments: this inserts nil in position 1.
    local t = {1, 2}
    table.insert(t, 1, nil)
    print(t[1], t[2], t[3])
    --> =nil	1	2
end
