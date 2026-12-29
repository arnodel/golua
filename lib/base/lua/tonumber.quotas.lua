-- tonumber charges CPU for the string it reads, whether it is a number or not.

local digits = ("1"):rep(4000)
local spaces = (" "):rep(4000)
local letters = ("a"):rep(4000)

for _, s in ipairs{digits, spaces, letters} do
    print(runtime.callcontext({kill={cpu=500}}, tonumber, s))
    print(runtime.callcontext({kill={cpu=500}}, tonumber, s, 10))
    print((runtime.callcontext({kill={cpu=2000}}, tonumber, s)))
    print((runtime.callcontext({kill={cpu=2000}}, tonumber, s, 10)))
end
--> =killed
--> =killed
--> =done
--> =done
--> =killed
--> =killed
--> =done
--> =done
--> =killed
--> =killed
--> =done
--> =done

print(runtime.callcontext({kill={cpu=10}}, tonumber, "123"))
--> =done	123
