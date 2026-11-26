package testcases;

import java.lang.annotation.ElementType;
import java.lang.annotation.Retention;
import java.lang.annotation.RetentionPolicy;
import java.lang.annotation.Target;
import java.util.List;

@Retention(RetentionPolicy.RUNTIME)
@Target(ElementType.TYPE_USE)
@interface Typed {
}

@Target(ElementType.TYPE_USE)
@interface Hidden {
}

public class TypeAnnotations<@Typed T> implements @Typed Runnable {
    List<@Typed String> names;

    public void run() {
    }

    @Hidden String convert(@Typed Object value) throws @Typed RuntimeException {
        @Typed String text = (@Typed String) value;
        return text;
    }
}
