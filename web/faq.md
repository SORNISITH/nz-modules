## Why did you make this?

Building one part of an app is easy. The hard part comes later, when all the parts must work together.

You add a login. Then you add payments, and payments must know who is logged in. Then uploads, and an upload belongs to a person too. Each part comes from another place, with its own idea of a user, a database and a page. After some weeks you don't work on your idea anymore. You write glue.

I wanted parts that know each other from the first day. That is the whole project.

## Where do these modules come from?

From real work. The core of these modules comes from my own production apps and from private jobs I did.

I did not copy whole apps. I took only the core part, the part that I needed again in the next project, and made it a module that works alone.

So this did not start as a plan for a framework. It started with things I had to build anyway.

## Why Go?

I like C. Nothing is hidden, and you feel the machine under your code. For a long time I wanted to build everything in C.

But a web app in C is hard. You fight with memory before you see your first page, and one small mistake can open the door for an attacker.

Go gave me most of what I like about C, without that fight:

- The language is small. You can keep it in your head.
- You get one program. Copy it to a server, start it, done.
- It is fast, and I don't need tricks for that.
- Code from last year still reads like normal text.

## Why not JavaScript, TypeScript or Python?

It is my taste. People build great things with them.

For me there is too much between my code and the machine: packages that need packages, build tools, config for the build tools. I care about performance, and on a server Go usually needs less memory and less time for the same work.

In the browser I do use JavaScript, because that is where it belongs. Just plain, without a framework.

## Why not a big framework?

I don't hate all of them. I hate the moment when the framework is harder than my problem.

You want a small form. But first you learn the folder rules, the life cycle, the plugin system and the words that only this framework uses. Some days, plain HTML, CSS and JavaScript from zero would be done sooner.

And what you learn there often stays there. What you learn here is mostly just Go.

## Why this way of configuration?

Because I want to open one file and see the whole app.

```go
files := fileapi.New(fileapi.Config{Router: r, Auth: auth, DB: db.DB})
err := files.Init()
```

- **No magic.** Nothing scans your folders or starts by itself. If it is not in `main.go`, it does not run.
- **Always the same.** You learn `New` and `Init` once, then you know how to start almost every module.
- **Small.** Most fields have a default. You write only what is different in your app.
- **Honest errors.** Something is missing? It tells you the name when the app starts, not when a customer clicks.

## What is different here?

| | Big framework | Packages from everywhere | These modules |
| --- | --- | --- | --- |
| Parts fit together | yes, inside the framework | you write the glue | yes |
| Take only one part | often hard | yes | yes |
| Change a part for your own | its way | yes | yes, a part is a Go interface |
| What you must learn first | a lot | something new each time | `Config`, `New`, `Init` |
| Help and answers online | a lot | depends | very little, it is new |

None of these ideas is new. What I care about is that they stay the same in every module.

## What do you think about AI slop?

It makes me feel bad.

I don't mean the tool. I mean code that nobody read. Somebody pastes it, it works on the first day, and on the second day nobody can explain it. Then the next person has to live with it.

My rule is simple: if you can't explain it, don't ship it. Keep it small, test it, and delete what you don't need.

If you find something here that looks like slop, [tell me](https://github.com/SORNISITH/nz-modules/issues). I mean it.

## What is good about it?

- You start with your idea, not with a login page.
- The parts share the same user, the same database and the same style.
- You can read the code. There is no hidden layer.
- One program is easy to put online, and cheap to run.
- You can leave. Take out one module, and the rest is still your Go code.

## And what is bad about it?

You should know this before you start:

- **I am one person.** There is no big team behind it. Sometimes an answer takes time.
- **It is young.** The versions start with `v0`, so something can still change.
- **You need some Go.** This is not a tool to click an app together.
- **It is made for Gin.** Other routers work, but with an adapter.
- **The pages are simple.** That is on purpose, but maybe you want more animation.
- **Few people use it so far.** You will not find a hundred answers when you search for an error.

If your company needs support on the phone, take something bigger. That is fine.

## Who is it for?

**For you,** if you like small code, want to know what your app does, and want to show it to real people soon.

**Not for you,** if you don't want to touch Go, or if you need a very large app with many teams from the first day.

## Can I use it for my own business?

- **The modules: yes.** They have the MIT license. Use them in your product, also when you sell it. Keep the license text.
- **The ready apps,** like `blog-app`: not for business. You can use and change them for yourself, for learning and for other things without profit.

Read the `LICENSE` file in each folder, that is what counts.

## How can I help?

Use it, break it, and tell me what was hard to understand. That helps me more than a star.

You can also [add your own module](https://sornisith.github.io/nz-modules/#add) or [support me](https://sornisith.github.io/support-me/).
