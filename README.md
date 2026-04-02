Design Patternها معمولاً در ۳ دسته اصلی تقسیم می‌شوند (طبقه‌بندی معروف **Gang of Four**). این دسته‌بندی مستقل از زبان است، اما در Go هم همین الگوها استفاده می‌شوند (با سبک Go مثل interface و composition).

من هر دسته را با **تعداد و نام Patternها** می‌گویم و اگر لازم باشد اشاره می‌کنم در Go چطور استفاده می‌شوند.

---

# 1️⃣ Creational Design Patterns
هدف: **ساختن objectها به شکل انعطاف‌پذیر**

تعداد: **5 Pattern**

1. **Factory Method**
2. **Abstract Factory**
3. **Builder**
4. **Prototype**
5. **Singleton**

توضیح کوتاه:

• **Factory Method**  
ساخت object را به یک factory واگذار می‌کند.

• **Abstract Factory**  
چند object مرتبط را با یک factory می‌سازد.

• **Builder**  
objectهای پیچیده را مرحله‌به‌مرحله می‌سازد.

• **Prototype**  
object جدید را با clone کردن object موجود می‌سازد.

• **Singleton**  
فقط یک instance از object وجود دارد.

نمونه استفاده در Go:

- Factory → constructor functions
- Singleton → `sync.Once`
- Builder → struct chaining
- Prototype → copy struct
- Abstract Factory → interface factories

---

# 2️⃣ Structural Design Patterns
هدف: **ساختار دادن به objectها و ارتباط بین آن‌ها**

تعداد: **7 Pattern**

1. **Adapter**
2. **Bridge**
3. **Composite**
4. **Decorator**
5. **Facade**
6. **Flyweight**
7. **Proxy**

توضیح کوتاه:

• **Adapter**  
یک interface را به interface دیگر تبدیل می‌کند.

• **Bridge**  
abstraction را از implementation جدا می‌کند.

• **Composite**  
objectها را در ساختار درختی مدیریت می‌کند.

• **Decorator**  
بدون تغییر object رفتار جدید اضافه می‌کند.

• **Facade**  
یک interface ساده برای سیستم پیچیده می‌دهد.

• **Flyweight**  
برای صرفه‌جویی در حافظه objectها را share می‌کند.

• **Proxy**  
یک object واسطه برای کنترل دسترسی ایجاد می‌کند.

نمونه در Go:

- Decorator → middleware ها
- Facade → service layer
- Adapter → wrapper interfaces
- Proxy → caching / lazy loading

---

# 3️⃣ Behavioral Design Patterns
هدف: **مدیریت رفتار و ارتباط بین objectها**

تعداد: **11 Pattern**

1. **Chain of Responsibility**
2. **Command**
3. **Interpreter**
4. **Iterator**
5. **Mediator**
6. **Memento**
7. **Observer**
8. **State**
9. **Strategy**
10. **Template Method**
11. **Visitor**

توضیح کوتاه:

• **Chain of Responsibility**  
درخواست از چند handler عبور می‌کند.

• **Command**  
درخواست را به یک object تبدیل می‌کند.

• **Interpreter**  
برای تفسیر زبان خاص.

• **Iterator**  
پیمایش collection بدون افشای ساختار.

• **Mediator**  
ارتباط بین objectها را مدیریت می‌کند.

• **Memento**  
ذخیره state قبلی object.

• **Observer**  
سیستم event / publish-subscribe.

• **State**  
رفتار object بر اساس state تغییر می‌کند.

• **Strategy**  
الگوریتم‌ها قابل تعویض هستند.

• **Template Method**  
الگوریتم ثابت با مراحل قابل override.

• **Visitor**  
اضافه کردن عملیات بدون تغییر object.

---

# خلاصه کل Design Patternها

کل Patternهای کلاسیک: **23**

Creational → **5**
- Factory Method
- Abstract Factory
- Builder
- Prototype
- Singleton

Structural → **7**
- Adapter
- Bridge
- Composite
- Decorator
- Facade
- Flyweight
- Proxy

Behavioral → **11**
- Chain of Responsibility
- Command
- Interpreter
- Iterator
- Mediator
- Memento
- Observer
- State
- Strategy
- Template Method
- Visitor

---

✅ نکته مهم درباره Go

در Go بعضی patternها خیلی رایج هستند:

خیلی رایج:
- Factory
- Strategy
- Decorator
- Adapter
- Observer
- Singleton
- Builder

کمتر استفاده می‌شوند:
- Visitor
- Interpreter
- Memento
- Flyweight

---

اگر بخواهی می‌توانم یک **نقشه یادگیری Design Pattern در Go** هم بدهم که:

- کدام‌ها مهم‌ترند
- ترتیب یادگیری
- مثال واقعی Go

(که معمولاً در مصاحبه‌های Go هم همین‌ها را می‌پرسند).