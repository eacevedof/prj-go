const SELECTOR_HELP_TIP = ".help-tip";
const SELECTOR_HELP_TIP_TEXT = ".help-tip-text";
// el "?" que va pegado al borde derecho: su texto se alinea a la derecha del "?"
const CSS_HELP_TIP_END = "help-tip-end";
// el texto solo se ve (CSS) mientras el "?" tiene el raton encima o el foco
const SELECTOR_HELP_TIP_OPEN = ":hover, :focus-within";
// separacion entre el "?" y su texto, y margen minimo con los bordes de la ventana (px)
const GAP_PX = 6;
const VIEWPORT_MARGIN_PX = 8;

/**
 * Ayudas "?" de toda la pagina (.help-tip con su .help-tip-text): el texto lo muestra el CSS al pasar el raton o al
 * enfocar el boton; aqui solo se coloca. Va en position: fixed para que no lo recorte un contenedor con scroll (los
 * modales): debajo del "?" si cabe, si no encima, y siempre dentro de la ventana. Un solo listener delegado en
 * document: vale tambien para lo que se pinte despues. Con scroll (de la pagina o de un modal) o al cambiar el tamaño
 * de la ventana el "?" se mueve: el texto abierto se recoloca.
 */
export class HelpTipView {

    static #instance = null;

    // el ultimo "?" colocado: el que hay que recolocar si se mueve la pagina
    #activeHelpTip = null;

    /**
     * @returns {HelpTipView}
     */
    static getInstance() {
        HelpTipView.#instance ??= new HelpTipView();
        return HelpTipView.#instance;
    }

    init() {
        document.addEventListener("mouseover", (event) => this.#onHelpTipActivated(event));
        document.addEventListener("focusin", (event) => this.#onHelpTipActivated(event));
        // capture: el scroll de un contenedor (un modal) no sube hasta document
        document.addEventListener("scroll", () => this.#onViewportChanged(), { capture: true, passive: true });
        window.addEventListener("resize", () => this.#onViewportChanged());
    }

    #onHelpTipActivated(event) {
        const helpTip = event.target instanceof Element ? event.target.closest(SELECTOR_HELP_TIP) : null;
        if (!helpTip) return;
        this.#activeHelpTip = helpTip;
        this.#place(helpTip);
    }

    #onViewportChanged() {
        const helpTip = this.#activeHelpTip;
        if (!helpTip) return;
        if (!helpTip.isConnected || !helpTip.matches(SELECTOR_HELP_TIP_OPEN)) {
            this.#activeHelpTip = null;
            return;
        }
        this.#place(helpTip);
    }

    #place(helpTip) {
        const helpTipText = helpTip.querySelector(SELECTOR_HELP_TIP_TEXT);
        if (!helpTipText) return;

        // se mide ya visible (el CSS lo muestra en :hover/:focus-within) y se coloca en el mismo frame
        const anchorRect = helpTip.getBoundingClientRect();
        const textRect = helpTipText.getBoundingClientRect();
        const spaceBelow = window.innerHeight - anchorRect.bottom - GAP_PX - VIEWPORT_MARGIN_PX;
        const top = textRect.height <= spaceBelow || anchorRect.top < textRect.height + GAP_PX
            ? anchorRect.bottom + GAP_PX
            : anchorRect.top - GAP_PX - textRect.height;
        const maxLeft = window.innerWidth - textRect.width - VIEWPORT_MARGIN_PX;
        const preferredLeft = helpTip.classList.contains(CSS_HELP_TIP_END) ? anchorRect.right - textRect.width : anchorRect.left;
        helpTipText.style.top = `${Math.max(VIEWPORT_MARGIN_PX, top)}px`;
        helpTipText.style.left = `${Math.max(VIEWPORT_MARGIN_PX, Math.min(preferredLeft, maxLeft))}px`;
    }
}
