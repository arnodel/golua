-- table.concat
local function mk(s, n)
    local t = {}
    for i = 1, n do
        t[i] = s
    end
    return t
end

-- Memory charged by calling f 10 times
local function used(f)
    local ctx = runtime.callcontext({kill={memory=100000}}, function()
        for i = 1, 10 do f() end
    end)
    return ctx.used.memory or 0
end

do
    s1000 = ("a"):rep(1000)

    -- table.concat uses memory

    local ctx, res = runtime.callcontext({kill={memory=5000}}, table.concat, mk(s1000, 4))
    print(ctx, #res)
    --> =done	4000
    print(ctx.used.memory >= 4000)
    --> =true

    print(runtime.callcontext({kill={memory=5000}}, table.concat, mk(s1000, 5)))
    --> =killed

    -- table.concat uses cpu
    local ctx, res = runtime.callcontext({kill={cpu=1000}}, table.concat, mk("x", 100))
    print(ctx, #res)
    --> =done	100
    print(ctx.used.cpu >= 100)
    --> =true

    print(runtime.callcontext({kill={cpu=1000}}, table.concat, mk("x", 1000)))
    --> =killed
end

-- table.insert
do
    -- cpu is consumed when inserting at the front
    local ctx = runtime.callcontext({kill={cpu=1000}}, table.insert, mk("x", 100), 1, "new")
    print(ctx)
    --> =done
    print(ctx.used.cpu >= 100)
    --> =true

    print(runtime.callcontext({kill={cpu=1000}}, table.insert, mk("x", 1000), 1, "new"))
    --> =killed

    -- at the back, cpu doesn't depend on the size of the table
    local ctx1 = runtime.callcontext({kill={cpu=1000}}, table.insert, mk("x", 100), "new")
    print(ctx)
    --> =done
    print(ctx.used.cpu >= 100)
    --> =true

    local ctx2 = runtime.callcontext({kill={cpu=1000}}, table.insert, mk("x", 1000), "new")
    print(ctx2)
    --> =done

    print(ctx2.used.cpu / ctx1.used.cpu < 1.2)
    --> =true
end

-- table.move
do
    -- table.move consumes memory

    local ctx = runtime.callcontext({kill={memory=20000}}, table.move, mk("x", 100), 1, 100, 101)
    print(ctx)
    --> =done

    print(runtime.callcontext({kill={memory=20000}}, table.move, mk("x", 1000), 1, 1000, 1001))
    --> =killed

    -- consumes no memory when the destination is already in the table
    ctx = runtime.callcontext({kill={memory=20000}}, table.move, mk("x", 1000), 1, 900, 101)
    print(ctx)
    --> =done
    print(ctx.used.memory < 1000)
    --> =true

    -- table.move consumes cpu

    local ctx = runtime.callcontext({kill={cpu=1000}}, table.move, mk("x", 100), 1, 100, 101)
    print(ctx)
    --> =done

    print(runtime.callcontext({kill={cpu=1000}}, table.move, mk("x", 1000), 1, 1000, 1001))
    --> =killed

    -- still consumes as much cpu when ranges overlap
    print(runtime.callcontext({kill={cpu=1000}}, table.move, mk("x", 1000), 1, 1000, 101))
    --> =killed
end

-- table.pack
do
    --table.pack consumes memory

    local ctx = runtime.callcontext({kill={memory=10000}}, table.pack, table.unpack(mk("x", 100)))
    print(ctx)
    --> =done

    print(runtime.callcontext({kill={memory=5000}}, table.pack, table.unpack(mk("x", 200))))
    --> =killed

    --table.pack consumes cpu

    local ctx = runtime.callcontext({kill={cpu=200}}, table.pack, table.unpack(mk("x", 100)))
    print(ctx)
    --> =done

    print(runtime.callcontext({kill={cpu=200}}, table.pack, table.unpack(mk("x", 200))))
    --> =killed

    -- table.pack charges the header of the table it creates, like a table
    -- constructor does
    print(used(function() return table.pack() end) == used(function() return {n=0} end))
    --> =true
end

-- table.create
do
    -- table.create charges the header of the table it creates, like a table
    -- constructor does (with memory limits it doesn't preallocate)
    print(used(function() return table.create(0, 0) end) == used(function() return {} end))
    --> =true
    print(used(function() return table.create(100, 100) end) == used(function() return {} end))
    --> =true
end

-- table.remove
do
    -- cpu is consumed when removing at the front
    local ctx = runtime.callcontext({kill={cpu=1000}}, table.remove, mk("x", 100), 1)
    print(ctx)
    --> =done
    print(ctx.used.cpu >= 100)
    --> =true

    print(runtime.callcontext({kill={cpu=1000}}, table.remove, mk("x", 1000), 1))
    --> =killed

    -- at the back, cpu doesn't depend on the size of the table
    local ctx1 = runtime.callcontext({kill={cpu=1000}}, table.remove, mk("x", 100))
    print(ctx)
    --> =done
    print(ctx.used.cpu >= 100)
    --> =true

    local ctx2 = runtime.callcontext({kill={cpu=1000}}, table.remove, mk("x", 1000))
    print(ctx2)
    --> =done

    print(ctx2.used.cpu / ctx1.used.cpu < 1.2)
    --> =true
end

-- table.sort
do
    -- table.sort consumes cpu
    local function unsorted(n)
        t = {}
        for i = 1, n do
            t[i] = n - i
        end
        return t
    end

    print(runtime.callcontext({kill={cpu=1000}}, table.sort, unsorted(10)))
    --> =done

    print(runtime.callcontext({kill={cpu=1000}}, table.sort, unsorted(500)))
    --> =killed
end

--  table.unpack
do
    -- table.unpack consumes no memory if the result is discarded. We wrap
    -- table.unpack in a function so as not to accumulate its results and
    -- consume memory in that way
    local ctx = runtime.callcontext({kill={memory=500}}, function(t) table.unpack(t) end, mk("x", 100))
    print(ctx)
    --> =done

    local ctx = runtime.callcontext({kill={memory=500}}, function(t) table.unpack(t) end, mk("x", 200))
    print(ctx)
    --> =done

    --table.unpack consumes cpu
    local ctx = runtime.callcontext({kill={cpu=200}}, table.unpack, mk("x", 100))
    print(ctx)
    --> =done

    print(runtime.callcontext({kill={cpu=200}}, table.unpack, mk("x", 200)))
    --> =killed
end

-- table.create quota tests
do
    local ctx = runtime.callcontext({kill={memory=10000}}, table.create, 100)
    print(ctx)
    --> =done
end

do
    local function fill_table()
        local t = table.create(50)
        for i = 1, 50 do
            t[i] = i
        end
        return t[1], t[25], t[50]
    end
    local ctx, a, b, c = runtime.callcontext({kill={memory=10000}}, fill_table)
    print(ctx, a, b, c)
    --> =done	1	25	50
end

do
    local function fill_large_table()
        local t = table.create(10000)
        -- table.create doesn't preallocate with quotas
        -- but filling it should still hit quota
        for i = 1, 10000 do
            t[i] = "large string that uses memory"
        end
    end
    print(runtime.callcontext({kill={memory=100}}, fill_large_table))
    --> =killed
end

-- A length that __len gives as a string is charged for.
do
    local digits = ("0"):rep(4000) .. "1"
    local t = setmetatable({"x"}, {__len=function() return digits end})
    print((runtime.callcontext({kill={cpu=500}}, table.concat, t)))
    --> =killed
    print((runtime.callcontext({kill={cpu=5000}}, table.concat, t)))
    --> =done
end
