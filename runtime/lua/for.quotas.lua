-- A for loop charges CPU for reading its start, limit and step if they are
-- strings.
local digits = ("0"):rep(4000) .. "1"

local function loop(start, stop, step)
    for i = start, stop, step do end
end

for _, args in ipairs{{digits, 0, 1}, {2, digits, 1}, {2, 1, digits}} do
    print((runtime.callcontext({kill={cpu=500}}, loop, table.unpack(args))))
    print((runtime.callcontext({kill={cpu=5000}}, loop, table.unpack(args))))
end
--> =killed
--> =done
--> =killed
--> =done
--> =killed
--> =done
