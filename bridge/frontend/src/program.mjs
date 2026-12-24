import ts from 'typescript'
import { existsSync, realpathSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { aliasesOf, projectRoot } from './aliases.mjs'
import { Source } from './source.mjs'
import { Sfc } from './vue.mjs'

/** The longest text a type is printed with in whole; past it the checker's own truncated print stands. */
const PRINTED = 1024

/** Vue's own declarations, shipped beside the bundle: what a bare import resolves to when the project has none installed. */
const SHIPPED = resolve(dirname(fileURLToPath(import.meta.url)), 'types')

/** The suffix that turns a `.vue` file into the TypeScript file its scripts are checked as. */
const VIRTUAL = '.ts'

const DEFAULTS = {
    strict: true,
    target: ts.ScriptTarget.ESNext,
    module: ts.ModuleKind.ESNext,
    moduleResolution: ts.ModuleResolutionKind.Bundler,
    allowJs: true,
    jsx: ts.JsxEmit.Preserve,
    skipLibCheck: true,
    resolveJsonModule: true,
}

/**
 * One TypeScript program over every scanned file. A `.vue` file is checked as `<file>.vue.ts`: the file's own text
 * with everything outside its script blocks blanked, so every offset in it is an offset in the `.vue` file and
 * `import X from './X.vue'` resolves to it the way TypeScript resolves any extension.
 */
export class Program {
    /**
     * `sources` maps each absolute path to its Source; `scripts` maps a `.vue` path to its checked text; `parsed`
     * are the files the program is built over, every scanned file unless a caller knows the smaller set that needs
     * one. A file left out is still read, and still resolved to as an import, so a run that needs a few files does
     * not pay for a program over the rest.
     */
    constructor(sources, scripts, parsed = [...sources.keys()]) {
        this.sources = sources
        // The type libraries this bridge ships are named under node_modules, never the folder it is installed in.
        this.renames = existsSync(SHIPPED) ? [[realpathSync(resolve(SHIPPED, 'node_modules')), 'node_modules']] : []
        this.virtual = new Map([...scripts].map(([path, text]) => [path + VIRTUAL, text]))
        const root = projectRoot(commonRoot([...sources.keys()]))
        this.root = root
        this.aliases = aliasesOf(root)
        this.options = this.optionsFor(root)
        this.host = this.hostFor()
        this.names = parsed.map((path) => (scripts.has(path) ? path + VIRTUAL : path))
        /** Each type the checker gives, as the contract describes it, by origin and depth: one checker, so one description. */
        this.described = new Map()
        this.texts = new Map()
    }

    /** The TypeScript program over every scanned file, built the first time a file needs it. */
    get program() {
        this.built ??= ts.createProgram(this.names, this.options, this.host)

        return this.built
    }

    /** The program's type checker. */
    get checker() {
        this.checking ??= this.program.getTypeChecker()

        return this.checking
    }

    /**
     * The type as the checker prints it, printed once: the text is the type's own, wherever it is met. A type whose
     * whole print runs past PRINTED is printed as the checker truncates it, ending in `...`: a library's object type
     * prints to a megabyte, and each type inside it to as much again, while its fields and members say it whole. The
     * longer print is bounded at twice PRINTED, so the checker stops building a type it was never going to keep.
     */
    printed(type) {
        if (!this.texts.has(type)) {
            const short = this.checker.typeToString(type)
            const whole = short.includes('...') ? this.checker.writeType(type, undefined, undefined, undefined, 2 * PRINTED) : short
            this.texts.set(type, whole.length > PRINTED ? short : whole)
        }

        return this.texts.get(type)
    }

    /** The source file TypeScript checked for a scanned path. */
    sourceFile(path) {
        return this.program.getSourceFile(this.virtual.has(path + VIRTUAL) ? path + VIRTUAL : path)
    }

    /** The absolute file an import specifier reaches from `fileName`, as the stream names it. */
    resolve(specifier, fileName) {
        const found = ts.resolveModuleName(specifier, fileName, this.options, this.host, this.resolutions).resolvedModule
        if (!found) return undefined

        return this.shown(resolve(found.resolvedFileName))
    }

    /** The real file an import specifier reaches from `fileName`, a `.vue` file by its own name; none when it reaches none. */
    resolveAbsolute(specifier, fileName) {
        const found = ts.resolveModuleName(specifier, fileName, this.options, this.host, this.resolutions).resolvedModule
        if (!found) return undefined
        const real = resolve(found.resolvedFileName)

        return this.virtual.has(real) ? real.slice(0, -VIRTUAL.length) : real
    }

    /** A file's name as the stream writes it: its real path, renamed. */
    shown(fileName) {
        const real = this.virtual.has(fileName) ? fileName.slice(0, -VIRTUAL.length) : fileName
        for (const [from, to] of this.renames) {
            if (real === from || real.startsWith(from + '/')) return to + real.slice(from.length)
        }

        return real
    }

    isLibrary(sourceFile) {
        return this.program.isSourceFileDefaultLibrary(sourceFile)
    }

    optionsFor(root) {
        const options = { ...DEFAULTS, ...configured(root) }
        const paths = { ...(options.paths ?? {}) }
        for (const { prefix, path } of this.aliases) {
            const key = prefix.endsWith('/') ? prefix + '*' : prefix + '/*'
            paths[key] ??= [path + '/*']
            paths[prefix.replace(/\/$/, '')] ??= [path]
        }
        options.paths = paths
        options.noEmit = true
        options.stableTypeOrdering = true
        options.allowNonTsExtensions = true

        return options
    }

    /**
     * The checked text of a component outside the scan that an import reaches: read from disk as a scanned one is
     * read, so `import X from '../X.vue'` resolves wherever X lives, as an import of a `.ts` file does.
     */
    unscanned(name) {
        if (!name.endsWith('.vue' + VIRTUAL)) return undefined
        const path = name.slice(0, -VIRTUAL.length)
        if (!existsSync(path)) return undefined
        const checked = new Sfc(Source.read(path)).checkedText()
        this.virtual.set(name, checked)

        return checked
    }

    hostFor() {
        const host = ts.createCompilerHost(this.options, true)
        const { fileExists, readFile, getSourceFile, directoryExists } = host
        const text = (name) => this.virtual.get(name) ?? this.unscanned(name) ?? (name.endsWith('.vue') ? undefined : this.sources.get(name)?.text)
        const exists = remembered((name) => fileExists.call(host, name))
        host.fileExists = (name) => text(name) !== undefined || exists(name)
        if (directoryExists) host.directoryExists = remembered((name) => directoryExists.call(host, name))
        this.resolutions = ts.createModuleResolutionCache(host.getCurrentDirectory(), (name) => host.getCanonicalFileName(name), this.options)
        host.readFile = (name) => text(name) ?? readFile.call(host, name)
        host.getSourceFile = (name, version, onError, create) => {
            const known = text(name)
            if (known === undefined) return getSourceFile.call(host, name, version, onError, create)

            return this.virtual.has(name) ? ts.createSourceFile(name, known, asModule(version), true, ts.ScriptKind.TS) : ts.createSourceFile(name, known, version, true)
        }

        if (existsSync(SHIPPED)) {
            host.resolveModuleNameLiterals = (literals, containingFile, redirected, options) => literals.map((literal) => {
                const found = ts.resolveModuleName(literal.text, containingFile, options, host, this.resolutions, redirected)
                if (found.resolvedModule || literal.text.startsWith('.')) return found

                return ts.resolveModuleName(literal.text, resolve(SHIPPED, 'index.ts'), options, host, this.resolutions, redirected)
            })
        }

        return host
    }
}


function asModule(version) {
    const options = typeof version === 'object' ? version : { languageVersion: version }

    return {
        ...options,
        setExternalModuleIndicator: (file) => {
            options.setExternalModuleIndicator?.(file)
            file.externalModuleIndicator ??= true
        },
    }
}

/** `ask` answered once for each name: a run reads a folder that does not change under it. */
function remembered(ask) {
    const answers = new Map()

    return (name) => {
        if (!answers.has(name)) answers.set(name, ask(name))

        return answers.get(name)
    }
}

/** The compiler options the nearest tsconfig.json above `root` sets, its referenced projects' paths merged in. */
function configured(root) {
    const found = ts.findConfigFile(root, ts.sys.fileExists)
    if (!found) return {}
    const options = parsed(found)
    if (options.paths) return options
    const references = ts.readConfigFile(found, ts.sys.readFile).config?.references ?? []
    for (const reference of references) {
        let path = resolve(dirname(found), reference.path)
        if (!path.endsWith('.json')) path = resolve(path, 'tsconfig.json')
        if (!ts.sys.fileExists(path)) continue
        const referenced = parsed(path)
        if (referenced.paths) return { ...options, paths: referenced.paths, baseUrl: referenced.baseUrl ?? options.baseUrl, pathsBasePath: referenced.pathsBasePath }
    }

    return options
}

function parsed(path) {
    const read = ts.readConfigFile(path, ts.sys.readFile)
    if (read.error) return {}

    return ts.parseJsonConfigFileContent(read.config, CONFIG_HOST, dirname(path), undefined, path).options
}

/** How a tsconfig is read for its options alone: its files and folders, `include` and `exclude`, are never listed, so
 * reading a config walks no folder; the Go side hands the bridge every file it reads. */
const CONFIG_HOST = {
    useCaseSensitiveFileNames: ts.sys.useCaseSensitiveFileNames,
    fileExists: ts.sys.fileExists,
    readFile: ts.sys.readFile,
    readDirectory: () => [],
}

function commonRoot(paths) {
    if (!paths.length) return process.cwd()
    let common = dirname(paths[0])
    for (const path of paths) {
        while (common !== '/' && !(path === common || path.startsWith(common + '/'))) common = dirname(common)
    }

    return common
}
