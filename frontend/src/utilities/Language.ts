import {langsEnum} from "@/enumerators/enums";

export default class Language {
    text:string = "";
    value:langsEnum = langsEnum.ENGLISH

    constructor(text:string, value: langsEnum) {
        this.text = text;
        this.value = value;
    }

    public static get langs():Language[] {
        return [
            new Language("العربية", langsEnum.ARABIC),
            new Language("Français", langsEnum.FRENCH),
            new Language("English", langsEnum.ENGLISH),
        ];
    }

    public static getActiveLang(browserLanguage:string):langsEnum {
        if (browserLanguage == undefined || browserLanguage.startsWith("en")){
            return langsEnum.ENGLISH
        }
        if (browserLanguage.startsWith("fr")){
            return langsEnum.FRENCH
        }
        if (browserLanguage.startsWith("ar")){
            return langsEnum.ARABIC
        }
        return langsEnum.ENGLISH
    }

}
