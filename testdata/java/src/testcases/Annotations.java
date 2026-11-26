package testcases;

import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;

@Retention(RetentionPolicy.RUNTIME)
@interface Visible {
}

@Retention(RetentionPolicy.CLASS)
@interface Invisible {
}

@Retention(RetentionPolicy.RUNTIME)
@interface Values {
    int number();

    String text() default "none";

    RetentionPolicy policy();

    Class<?> type();

    Visible nested();

    long[] array();
}

@Visible
@Invisible
public class Annotations {
    @Visible
    @Invisible
    private int field;

    @Visible
    @Invisible
    public void method(@Visible @Invisible int parameter) {
    }

    @Values(
        number = 7,
        text = "seven",
        policy = RetentionPolicy.SOURCE,
        type = String.class,
        nested = @Visible,
        array = {1L, 2L}
    )
    public void values() {
    }
}
