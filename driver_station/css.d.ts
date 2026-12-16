declare module '*.css' {
    const content: void
    export default content
}

declare module '*.module.css' {
    const content: { readonly [className: string]: string }
    export default content
}
