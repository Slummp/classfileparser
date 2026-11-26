package testcases;

public class Constants {
    public static final int FIELD = 7;

    static int intConstant() {
        return 100000;
    }

    static float floatConstant() {
        return 3.25f;
    }

    static long longConstant() {
        return 1234567890123L;
    }

    static double doubleConstant() {
        return 2.5;
    }

    static String stringConstant() {
        return "constant";
    }

    static String unicodeConstant() {
        return "\u00e9\u0000\u20ac\ud83d\ude00";
    }

    static String unpairedSurrogate() {
        return "\ud800";
    }

    static Class<?> classConstant() {
        return String.class;
    }

    static int byteConstant() {
        return -100;
    }

    static int shortConstant() {
        return 1000;
    }

    static long smallLong() {
        return 1L;
    }
}
